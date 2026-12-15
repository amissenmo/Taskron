import requests, os, json
os.environ["NO_PROXY"]="127.0.0.1,localhost"
B="http://127.0.0.1:8090/api"
def login(u,p="Demo@12345"):
    r=requests.post(B+"/auth/login",json={"username":u,"password":p}); assert r.status_code==200,(u,r.text)
    s=requests.Session(); s.headers["Authorization"]="Bearer "+r.json()["access"]; s.me=r.json()["user"]; return s
def ok(r,code=(200,201,204)):
    if r.status_code not in (code if isinstance(code,tuple) else (code,)):
        print("FAIL", r.request.method, r.url, r.status_code, r.text[:400]); raise SystemExit(1)
    return r.json() if r.content and r.headers.get("content-type","").startswith("application/json") else None
cus, sv, dev, pm, sup, om, adm = [login(u) for u in ["customer","supervisor","dev","pm","support","orgmanager","admin"]]
# customer defines a task -> lands with supervisor
t = ok(cus.post(B+"/tasks", json={"title":"خطای پرداخت با کارت ملت","description":"بعد از پرداخت، صفحه سفید می‌شود","category":"پرداخت","type":"bug","priority":"high","project_id":1}))
key=t["key"]; print("customer task", key)
d=ok(sv.get(B+f"/tasks/{key}")); print(" holder:", d["task"]["holder"], "status:", d["task"]["status"], "actions refer:", d["actions"]["refer"])
# dev cannot create top-level
r=dev.post(B+"/tasks", json={"title":"x"}); print(" dev top-level ->", r.status_code)
# customer may only refer to supervisor
targets=ok(cus.get(B+f"/tasks/{key}/refer-targets")); print(" customer refer targets roles:", {p["role"] for p in targets["people"]})
# supervisor refers to PM then PM to developer
pmid=pm.me["id"]; devid=dev.me["id"]
ok(sv.post(B+f"/tasks/{key}/refer", json={"to_user":pmid,"note":"لطفاً در اسپرینت جاری"}))
ok(pm.post(B+f"/tasks/{key}/refer", json={"to_user":devid,"note":"علی جان بررسی کن"}))
d=ok(dev.get(B+f"/tasks/{key}")); print(" after referral assignee:", d["task"]["assignee"], d["task"]["status"], "refs:", len(d["referrals"]), "statuses:", [x["value"] for x in d["actions"]["statuses"]])
# agent suggestion for the dev
a=ok(dev.post(B+"/agent/suggest", json={"target_type":"task","target_key":key}))
print(" agent engine:", a["engine"], "sources:", [ (s["title"], round(s["score"],3)) for s in a["sources"]])
print(" answer head:", a["answer"][:160].replace("\n"," | "))
# dislike + real solution teaches the agent
fb=ok(dev.post(B+"/agent/feedback", json={"suggestion_id":a["suggestion_id"],"vote":-1,"comment":"کش مرورگر سرویس‌ورکر قدیمی بود؛ نسخه service worker بالا رفت و هدر Cache-Control: no-cache برای index.html گذاشتیم."}))
print(" feedback:", fb["detail"])
# dev subtask, worker moves
st=ok(dev.post(B+"/tasks", json={"title":"بررسی لاگ‌های درگاه","parent_key":key})); print(" subtask", st["key"])
ok(dev.post(B+f"/tasks/{key}/status", json={"status":"in_progress"}))
r=dev.post(B+f"/tasks/{key}/status", json={"status":"done"}); print(" dev close ->", r.status_code)
r=sv.post(B+f"/tasks/{key}/status", json={"status":"done"}); print(" close with open subtask ->", r.status_code, r.json()["detail"])
ok(dev.post(B+f"/tasks/{st['key']}/status", json={"status":"in_progress"}))
ok(sv.post(B+f"/tasks/{st['key']}/status", json={"status":"done"}))
ok(dev.patch(B+f"/tasks/{key}", json={"resolution":"service worker به‌روزرسانی شد و کش index.html غیرفعال شد.","spent_hours":3}))
ok(dev.post(B+f"/tasks/{key}/comments", json={"body":"@supervisor انجام شد، لطفاً تأیید کنید"}))
ok(sv.post(B+f"/tasks/{key}/status", json={"status":"done"}))
# a later similar task: agent should now rank the learned items
t2=ok(pm.post(B+"/tasks", json={"title":"صفحه سفید بعد از پرداخت در موبایل","category":"پرداخت","project_id":2}))
a2=ok(pm.post(B+"/agent/suggest", json={"target_type":"task","target_key":t2["key"]}))
print(" learned ranking:", [(s["source_type"], s["title"][:30], s["likes"]) for s in a2["sources"]][:4])
ok(pm.post(B+"/agent/feedback", json={"suggestion_id":a2["suggestion_id"],"vote":1}))
h=ok(pm.get(B+f"/agent/history?target_type=task&target_key={t2['key']}")); print(" history:", len(h), h[0]["my_vote"])
# tickets
tk=ok(cus.post(B+"/tickets", json={"subject":"پیامک تأیید نمی‌رسد","body":"از صبح","category":"پیامک","priority":"high"})); print("ticket", tk["number"])
ok(sup.post(B+f"/tickets/{tk['id']}/messages", json={"body":"در حال بررسی"}))
ok(sup.post(B+f"/tickets/{tk['id']}/messages", json={"body":"یادداشت داخلی","internal":True}))
m=ok(cus.get(B+f"/tickets/{tk['id']}")); print(" customer sees msgs:", len(m["messages"]), "status", m["ticket"]["status"])
ta=ok(sup.post(B+f"/tickets/{tk['id']}/messages", json={"body":"اعتبار پنل شارژ شد"}))
tt=ok(sup.post(B+"/tasks", json={"title":"بررسی پنل پیامک","ticket_id":tk["id"],"refer_to_id":sv.me["id"]})); print(" ticket->task", tt["key"])
ok(sup.patch(B+f"/tickets/{tk['id']}", json={"status":"closed","resolution":"اعتبار پنل پیامک شارژ شد."}))
ok(cus.post(B+"/satisfaction", json={"target_type":"ticket","target_id":tk["id"],"score":5,"comment":"عالی"}))
ok(sup.post(B+"/followups", json={"title":"افزایش تیکت‌های پیامک","severity":"high"}))
# mail
ok(cus.post(B+"/mail", json={"to_id":sup.me["id"],"subject":"سؤال قرارداد","body":"سلام"}))
mb=ok(sup.get(B+"/mail")); print(" support inbox unread:", mb["unread"])
r=cus.post(B+"/mail", json={"to_id":dev.me["id"],"subject":"x","body":"y"}); print(" customer->dev mail ->", r.status_code)
# letters, review
l=ok(dev.post(B+"/letters", json={"title":"درخواست دوره آموزشی","body":"...","kind":"request"}))
ok(sv.post(B+f"/letters/{l['id']}/review", json={"status":"approved","note":"موافقت"}))
rv=ok(dev.post(B+"/reviews", json={"title":"fix payment","repo_url":"https://git.example.com/x","task_key":key}))
ok(sv.post(B+f"/reviews/{rv['id']}/decide", json={"status":"approved","score":5}))
# payments
p=ok(cus.post(B+"/payments", json={"amount":250000000,"ref_no":"998877","paid_on":"1405/09/18","project_id":1}))
ok(om.post(B+f"/payments/{p['id']}/decide", json={"status":"confirmed"}))
r=cus.post(B+f"/payments/{p['id']}/decide", json={"status":"confirmed"}); print(" customer confirm ->", r.status_code)
# seat limit: org2 has limit 10
u=ok(adm.post(B+"/users", json={"username":"seat.test","password":"Strong123","name":"تست","role":"developer","org_id":1,"unit_id":1}))
ok(adm.patch(B+"/orgs/2", json={"name":"سازمان آزمایشی دوم","seat_limit":1}))
r=adm.post(B+"/users", json={"username":"seat.test2","password":"Strong123","name":"تست","role":"developer","org_id":2}); print(" seat limit ->", r.status_code, r.json().get("detail"))
r=om.post(B+"/users", json={"username":"evil","password":"Strong123","name":"x","role":"super_admin"}); print(" OM creates SA ->", r.status_code)
# exports
for path in ["/tasks","/tickets","/users","/audit","/payments","/satisfaction","/letters","/reviews","/followups","/projects","/units","/orgs","/agent/knowledge","/reports?type=staff","/reports?type=trend","/reports?type=finance"]:
    sep="&" if "?" in path else "?"
    r=adm.get(B+path+sep+"export=xlsx"); 
    if r.status_code!=200 or r.content[:2]!=b"PK": print(" EXPORT FAIL", path, r.status_code, r.text[:200])
print(" exports ok")
au=ok(adm.get(B+"/audit?period=today")); print(" audit periods:", [(p["label"],p["count"]) for p in au["periods"]])
st=ok(adm.get(B+"/agent/stats")); print(" agent stats:", st["stats"])
print("ALL FLOWS OK")
