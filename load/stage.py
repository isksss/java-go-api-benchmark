import json, sys
m = json.load(open(sys.argv[1]))["metrics"]
v = lambda k: m.get(k, {}).get("values", {})
d = v("http_req_duration{phase:measure}")
reqs = v("http_reqs{phase:measure}").get("count", 0)
failed = v("http_req_failed{phase:measure}").get("passes", 0)
dropped = int(v("dropped_iterations").get("count", 0))
err = (failed + dropped) / max(1, reqs + dropped)
apis = {k.split("api:")[1].rstrip("}"): x["values"].get("p(99)", 0) for k, x in m.items()
        if k.startswith("http_req_duration{phase:measure,api:")}
worst = max(apis.items(), key=lambda t: t[1], default=("-", 0))
ok = d.get("p(99)", 1e9) <= 200 and err < 0.001 and all(p <= (1000 if a == "A01" else 500) for a, p in apis.items())
print(f'{sys.argv[2]:>6} req/s  実際 {reqs / float(sys.argv[3]):7.1f}/s  p99 {d.get("p(99)", 0):7.1f}ms  '
      f'エラー率 {err*100:6.3f}%  dropped {dropped}  最も遅いAPI {worst[0]} p99 {worst[1]:.1f}ms  {"OK" if ok else "NG"}')
