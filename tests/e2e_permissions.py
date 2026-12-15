import requests, sys, json, os
os.environ["NO_PROXY"]="127.0.0.1,localhost"
B="http://127.0.0.1:8090/api"
def login(u):
    r=requests.post(B+"/auth/login",json={"username":u,"password":"Demo@12345"}); assert r.status_code==200,(u,r.text)
    s=requests.Session(); s.headers["Authorization"]="Bearer "+r.json()["access"]; return s
fails=[]
def chk(name, r, want):
    ok = r.status_code in (want if isinstance(want,(list,tuple)) else [want])
    if not ok: fails.append((name, r.status_code, r.text[:300]))
    return r
roles=["admin","orgmanager","pm","supervisor","dev","support","customer"]
gets=["/auth/me","/meta","/dashboard","/counters","/notifications","/orgs","/units","/users","/people","/projects","/projects/1","/projects/1/board",
 "/tasks","/tasks?q=پرداخت","/tasks/categories","/tickets","/tickets/1","/mail","/letters","/reviews","/followups","/satisfaction","/payments",
 "/reports?type=staff","/reports?type=projects","/reports?type=tickets","/reports?type=trend","/reports?type=finance","/reports?type=satisfaction",
 "/audit","/audit?period=today","/audit?period=last_week","/admin/api","/agent/stats","/agent/knowledge"]
matrix={}
for u in roles:
    s=login(u); matrix[u]={}
    for g in gets:
        r=s.get(B+g); matrix[u][g]=r.status_code
        if r.status_code>=500: fails.append((u,g,r.status_code,r.text[:300]))
for g in gets:
    print(f"{g:32s}", " ".join(f"{matrix[u][g]:>3}" for u in roles))
print("FAILS",fails)
