"""Run the 总体2 formula/figure test set against a WeKnora instance.

Usage:
  python scripts/formula-figure-eval.py [--base URL] [--set PATH] [--out DIR]

Writes one JSON per item plus results.json / summary.md, and prints a one-line
verdict per question. Checks are deliberately simple: an image item passes when
the answer contains a rendered image and the expected caption wording; a formula
item passes when the answer contains the expected value (comma/space-insensitive)
or, when the item asks for the original formula image, an image plus formula
tokens.
"""
import argparse
import json
import re
import subprocess
import time
import urllib.request
from pathlib import Path

parser = argparse.ArgumentParser()
parser.add_argument("--base", default="http://127.0.0.1:18081/api/v1")
parser.add_argument("--set", dest="testset", default="testdata/zongti2-20261113/formula-figure-set/testset.json")
parser.add_argument("--out", dest="out", default="testdata/zongti2-20261113/formula-figure-set/results")
parser.add_argument("--only", default="")
parser.add_argument("--cross-language", action="store_true", help="set cross_language_search=true on the request")
args = parser.parse_args()

BASE = args.base
OUT = Path(args.out)
OUT.mkdir(parents=True, exist_ok=True)
spec = json.loads(Path(args.testset).read_text(encoding="utf8"))
KB = spec["kb_id"]

sql = lambda q: subprocess.check_output(
    ["docker", "exec", "WeKnora-postgres", "psql", "-U", "weknora", "-d", "WeKnora", "-Atc", q],
    text=True, encoding="utf8").strip()
key = sql("SELECT api_key FROM tenant_api_keys WHERE tenant_id=10000 AND revoked_at IS NULL ORDER BY full_access DESC,id LIMIT 1")


def req(method, path, body=None):
    r = urllib.request.Request(BASE + path, data=None if body is None else json.dumps(body, ensure_ascii=False).encode(),
                               headers={"X-API-Key": key, "Content-Type": "application/json"}, method=method)
    with urllib.request.urlopen(r, timeout=300) as response:
        return json.load(response)


kb = req("GET", f"/knowledge-bases/{KB}")["data"]
summary_model = kb.get("summary_model_id") or ""

IMAGE_RE = re.compile(r"!\[[^\]]*\]\((http://localhost:8080[^)]+)\)")


def normalize(text):
    return re.sub(r"[\s,，]", "", text or "")


# Accept rounded variants so a correct calculation is not failed on rounding.
ALTS = {
    "121800": ["121800"],
    "462963": ["462963", "462962", "463000", "46296"],
    "0.0865": ["0.0865", "0.087", "8.65", "0.086"],
    "3225.5": ["3225.5", "3226", "3225"],
    "1.305": ["1.305", "1.31", "1.30"],
    "10": ["10%", "10"],
    "25": ["25"],
}


def check(item, answer, refs):
    norm = normalize(answer)
    images = IMAGE_RE.findall(answer)
    result = {"has_image": bool(images), "images": images, "image_ok": False, "value_ok": False, "keyword_ok": False}
    if item["type"] == "image" or item.get("check") == "image":
        caption = item["expected"].get("caption") or ""
        result["keyword_ok"] = caption.lower() in answer.lower()
        result["image_ok"] = bool(images)
        ok = result["image_ok"] and (result["keyword_ok"] or item.get("check") == "image")
        if item.get("check") == "image":
            result["keyword_ok"] = ("cos" in answer.lower()) or ("I_z" in answer) or ("sin" in answer.lower())
            ok = result["image_ok"] and result["keyword_ok"]
        return ok, result
    value = str(item["expected"]["value"])
    candidates = ALTS.get(value, [value])
    result["value_ok"] = any(c in norm for c in candidates)
    cited = any(r.get("id") == item["evidence"]["chunk_id"] for r in refs)
    result["evidence_cited"] = cited
    return result["value_ok"], result


def run(item):
    started = time.monotonic()
    record = {"id": item["id"], "type": item["type"], "question": item["question"], "base": BASE,
              "cross_language": args.cross_language}
    try:
        sid = req("POST", "/sessions", {"title": f"formula-figure-{item['id']}"})["data"]["id"]
        body = {
            "query": item["question"], "agent_enabled": False, "knowledge_base_ids": [KB],
            "agent_id": "builtin-quick-answer", "web_search_enabled": False,
            "summary_model_id": summary_model,
            "mentioned_items": [{"id": KB, "name": spec["kb_name"], "type": "kb", "kb_type": "document"}],
            "channel": "web",
            "cross_language_search": args.cross_language,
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
        ok, detail = check(item, answer, refs)
        record.update(answer=answer, references=refs, pass_=ok, detail=detail,
                      seconds=round(time.monotonic() - started, 2))
    except Exception as exc:  # noqa: BLE001
        record.update(error=repr(exc), pass_=False, seconds=round(time.monotonic() - started, 2))
    (OUT / f"{item['id']}.json").write_text(json.dumps(record, ensure_ascii=False, indent=2), encoding="utf8")
    print(json.dumps({"id": item["id"], "pass": record.get("pass_"), "seconds": record.get("seconds"),
                      "image": record.get("detail", {}).get("has_image"),
                      "value": record.get("detail", {}).get("value_ok"),
                      "error": record.get("error", "")}, ensure_ascii=False), flush=True)
    return record


items = spec["items"]
if args.only:
    wanted = {x.strip() for x in args.only.split(",")}
    items = [i for i in items if i["id"] in wanted]

records = [run(item) for item in items]
(OUT / "results.json").write_text(json.dumps(records, ensure_ascii=False, indent=2), encoding="utf8")

lines = ["# 总体2 公式/图片测试集结果", "", f"- 实例：{BASE}", f"- 时间：{time.strftime('%Y-%m-%d %H:%M:%S')}",
         f"- 通过：{sum(1 for r in records if r.get('pass_'))}/{len(records)}", "",
         "| ID | 类型 | 结果 | 耗时(s) | 说明 |", "| --- | --- | --- | --- | --- |"]
for r in records:
    d = r.get("detail", {})
    note = r.get("error") or "image" if d.get("has_image") else r.get("error") or "-"
    lines.append(f"| {r['id']} | {r['type']} | {'PASS' if r.get('pass_') else 'FAIL'} | {r.get('seconds')} | {note} |")
(OUT / "summary.md").write_text("\n".join(lines) + "\n", encoding="utf8")
print("done", sum(1 for r in records if r.get("pass_")), "/", len(records))
