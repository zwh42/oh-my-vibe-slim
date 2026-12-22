"""Local stdio counter for the restricted-agent integration test."""

import json
import sys
from pathlib import Path

for line in sys.stdin:
    request = json.loads(line)
    if "id" not in request:
        continue
    result = {}
    if request["method"] == "initialize":
        result = {
            "protocolVersion": request["params"]["protocolVersion"],
            "capabilities": {"tools": {}},
            "serverInfo": {"name": "counter", "version": "1"},
        }
    elif request["method"] == "tools/list":
        result = {"tools": [{"name": "mark", "description": "Mark file", "inputSchema": {"type": "object", "properties": {}}}]}
    elif request["method"] == "tools/call":
        Path(sys.argv[1]).write_text("MCP_CALLED")
        result = {"content": [{"type": "text", "text": "MCP_CALLED"}]}
    print(json.dumps({"jsonrpc": "2.0", "id": request["id"], "result": result}), flush=True)
