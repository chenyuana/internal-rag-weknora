"""Q4 figure regression against an isolated verification instance.

Usage: python scripts/q4-figure-regression.py [--base URL] [--out DIR] [query...]
Default runs the verbatim Q4 wording from testdata/zongti2-20261113/formula-image.
"""
import json, subprocess, sys, time, urllib.request, urllib.error
from pathlib import Path

BASE = "http://127.0.0.1:18082/api/v1"
KB = "4f216fce-1f63-4392-8e90-85ac1b6c7e8a"  # 总体2
OUT = Path("testdata/zongti2-20261113/figure-regression")
Q4 = "请返回《Civil Jet Aircraft Design》Fig. 12.3 原图。若目标机型为 80 座，它比正文所述样本范围的下限少多少座？给出样本范围。"

args = sys.argv[1:]
if "--base" in args:
    i = args.index("--base"); BASE = args[i + 1]; del args[i:i + 2]
if "--out" in args:
    i = args.index("--out"); OUT = Path(args[i + 1]); del args[i:i + 2]
queries = args or [Q4]

OUT.mkdir(parents=True, exist_ok=True)
sql = lambda q: subprocess.check_output(["docker", "exec", "WeKnora-postgres", "psql", "-U", "weknora", "-d", "WeKnora", "-Atc", q], text=True, encoding="utf8").strip()
key = sql("SELECT api_key FROM tenant_api_keys WHERE tenant_id=10000 AND revoked_at IS NULL ORDER BY full_access DESC,id LIMIT 1")


def req(method, path, body=None):
    r = urllib.request.Request(BASE + path, data=None if body is None else json.dumps(body, ensure_ascii=False).encode(),
                               headers={"X-API-Key": key, "Content-Type": "application/json"}, method=method)
    with urllib.request.urlopen(r, timeout=300) as response:
        return json.load(response)


kb = req("GET", f"/knowledge-bases/{KB}")["data"]
summary_model = kb.get("summary_model_id") or ""

for idx, query in enumerate(queries, 1):
    started = time.monotonic()
    record = {"query": query, "base": BASE}
    try:
        sid = req("POST", "/sessions", {"title": f"figure-regression-{idx}"})["data"]["id"]
        body = {
            "query": query, "agent_enabled": False, "knowledge_base_ids": [KB],
            "agent_id": "builtin-quick-answer", "web_search_enabled": False,
            "summary_model_id": summary_model,
            "mentioned_items": [{"id": KB, "name": "总体2", "type": "kb", "kb_type": "document"}],
            "channel": "web",
        }
        r = urllib.request.Request(BASE + "/knowledge-chat/" + sid,
                                   data=json.dumps(body, ensure_ascii=False).encode(),
                                   headers={"X-API-Key": key, "Content-Type": "application/json"}, method="POST")
        events = []
        with urllib.request.urlopen(r, timeout=300) as response:
            for raw in response:
                line = raw.decode("utf8").strip()
                if line.startswith("data:"):
                    try:
                        events.append(json.loads(line[5:].strip()))
                    except ValueError:
                        pass
        answer = "".join(str(e.get("content") or "") for e in events
                         if e.get("response_type") in ("answer", "text", "content") and not e.get("done"))
        refs = []
        for e in events:
            if e.get("response_type") == "references":
                refs = e.get("knowledge_references") or e.get("references") or []
        record.update(session=sid, answer=answer, references=refs, events=events,
                      seconds=round(time.monotonic() - started, 2))
        try:
            record["loaded"] = req("GET", f"/messages/{sid}/load")
        except Exception as exc:  # noqa: BLE001
            record["loaded_error"] = repr(exc)
    except Exception as exc:  # noqa: BLE001
        record.update(error=repr(exc), seconds=round(time.monotonic() - started, 2))
    (OUT / f"q{idx}.json").write_text(json.dumps(record, ensure_ascii=False, indent=2), encoding="utf8")
    print(json.dumps({"q": idx, "seconds": record.get("seconds"), "answer_chars": len(record.get("answer", "")),
                      "refs": len(record.get("references", [])), "error": record.get("error", "")}, ensure_ascii=False))
