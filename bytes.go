package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"unicode/utf8"
)

// A separate UTF-8 allowance for one excerpt, brief or result. No tokenizer
// assumptions: never use a byte count as a provider window or compaction limit.
const maxTextBytes = 1 << 30

func parseBytes(s string) (int, error) {
	s = strings.ToLower(s)
	if s == "auto" {
		return 0, nil
	}
	end := 0
	for end < len(s) && s[end] >= '0' && s[end] <= '9' {
		end++
	}
	n, err := strconv.ParseUint(s[:end], 10, 32)
	scale := map[string]int{"": 1, "b": 1, "k": 1000, "kb": 1000, "kib": 1024, "m": 1000000, "mb": 1000000, "mib": 1 << 20}[s[end:]]
	if err != nil || n == 0 || scale == 0 || n > uint64(maxTextBytes/scale) {
		return 0, errors.New("expected auto or 1 to 1073741824 bytes, e.g. 200KB or 200KiB")
	}
	return int(n) * scale, nil
}

func textLimit(n int) string {
	if n == 0 {
		return ""
	}
	return fmt.Sprintf(" Limit each excerpt, brief and result to %d UTF-8 bytes as well. If it will not fit, give a path and the missing evidence.", n)
}

// Stream a complete UTF-8 prefix. Never silently make a partial log look whole.
func clip(in io.Reader, out io.Writer, limit int) error {
	r := bufio.NewReader(in)
	w := bufio.NewWriter(out)
	for {
		ch, size, err := r.ReadRune()
		if err == io.EOF {
			return w.Flush()
		}
		if err != nil {
			return err
		}
		if ch == utf8.RuneError && size == 1 {
			return errors.New("invalid UTF-8 input")
		}
		if size > limit {
			if err := w.Flush(); err != nil {
				return err
			}
			return errors.New("truncated at UTF-8 byte limit, incomplete evidence")
		}
		if _, err = w.WriteRune(ch); err != nil {
			return err
		}
		limit -= size
	}
}

// Keep ~20% head and ~80% tail (where test and compiler errors usually appear)
// within limit UTF-8 bytes, streaming in O(limit) memory. Returns an error on
// truncation so partial logs are never mistaken for complete evidence.
func clipHeadTail(in io.Reader, out io.Writer, limit int) error {
	r := bufio.NewReader(in)
	w := bufio.NewWriter(out)
	var buf [utf8.UTFMax]byte
	if limit < 64 {
		return clip(r, out, limit)
	}
	headBudget := (limit - 48) / 5
	tailBudget := limit - 48 - headBudget
	head := make([]byte, 0, min(limit, 4096))
	var tail []byte
	var total int64
	overflow := false
	for {
		ch, size, err := r.ReadRune()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		if ch == utf8.RuneError && size == 1 {
			return errors.New("invalid UTF-8 input")
		}
		n := utf8.EncodeRune(buf[:], ch)
		total += int64(n)
		if !overflow {
			if len(head)+n <= limit {
				head = append(head, buf[:n]...)
				continue
			}
			// Transition to head+tail mode: split existing prefix into head and rolling tail.
			overflow = true
			cut := 0
			for cut < len(head) {
				_, rs := utf8.DecodeRune(head[cut:])
				if cut+rs > headBudget {
					break
				}
				cut += rs
			}
			rem := head[cut:]
			head = append([]byte(nil), head[:cut]...)
			tail = make([]byte, 0, tailBudget+utf8.UTFMax)
			tail = append(tail, rem...)
		}
		tail = append(tail, buf[:n]...)
		for len(tail) > tailBudget {
			_, rs := utf8.DecodeRune(tail)
			tail = tail[rs:]
		}
	}
	if !overflow {
		if _, err := w.Write(head); err != nil {
			return err
		}
		return w.Flush()
	}
	var marker string
	for {
		omitted := total - int64(len(head)) - int64(len(tail))
		marker = fmt.Sprintf("\n[... omitted %d bytes ...]\n", omitted)
		if len(head)+len(marker)+len(tail) <= limit || len(tail) == 0 {
			break
		}
		_, rs := utf8.DecodeRune(tail)
		tail = tail[rs:]
	}
	for len(head)+len(marker)+len(tail) > limit && len(head) > 0 {
		_, rs := utf8.DecodeLastRune(head)
		head = head[:len(head)-rs]
		omitted := total - int64(len(head)) - int64(len(tail))
		marker = fmt.Sprintf("\n[... omitted %d bytes ...]\n", omitted)
	}
	if _, err := w.Write(head); err != nil {
		return err
	}
	if len(head)+len(marker)+len(tail) <= limit {
		if _, err := w.WriteString(marker); err != nil {
			return err
		}
	}
	if _, err := w.Write(tail); err != nil {
		return err
	}
	if err := w.Flush(); err != nil {
		return err
	}
	return errors.New("truncated at UTF-8 byte limit, incomplete evidence")
}
