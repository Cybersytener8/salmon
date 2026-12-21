"""User-session updater for the public Salmon repository. No GitHub token needed."""
import json, logging, os, subprocess, time, urllib.request
from pathlib import Path

root = Path(__file__).resolve().parent
repo = "Cybersytener8/salmon"
os.environ.update(GIT_TERMINAL_PROMPT="0", GOTOOLCHAIN="local", GOWORK="off", CGO_ENABLED="0")
def run(*args, cwd=root):
    return subprocess.check_output(args, cwd=cwd, stderr=subprocess.STDOUT, creationflags=subprocess.CREATE_NO_WINDOW).decode().strip()

def ps(command):
    return run("powershell.exe", "-NoProfile", "-NonInteractive", "-Command", "[Console]::OutputEncoding=[Text.Encoding]::UTF8; "+command+"; exit 0").lstrip("\ufeff")

def update():
    if Path("pending").exists():
        return
    with urllib.request.urlopen(f"https://api.github.com/repos/{repo}/actions/workflows/checks.yml/runs?branch=main&event=push&per_page=1", timeout=15) as response:
        result = json.load(response)["workflow_runs"][0]
    sha = result["head_sha"]
    if result["conclusion"] != "success" or result["head_repository"]["full_name"].lower()!=repo.lower():
        return
    if Path("version").exists() and Path("version").read_text()==sha:
        return
    if not Path("source/.git").exists():
        run("git","clone","--depth=1","--no-checkout","https://github.com/"+repo+".git","source")
    run("git","fetch","--depth=1","origin","main",cwd="source")
    if run("git","rev-parse","FETCH_HEAD",cwd="source")!=sha:
        return
    run("git","checkout","--detach","--force",sha,cwd="source")
    run("go","build","-trimpath","-o",str(root/"build.exe"),".",cwd="source/server")
    os.replace("build.exe","next.exe")
    if Path("salmon.exe").read_bytes()!=Path("next.exe").read_bytes():
        Path("pending").write_text(sha)
    else:
        Path("version").write_text(sha)

def serve():
    ip=Path("ip").read_text()
    network=ps("(Get-NetIPAddress -AddressFamily IPv4 -IPAddress '"+ip+"' -ErrorAction SilentlyContinue | Get-NetConnectionProfile -ErrorAction SilentlyContinue).Name")
    if not network or network!=Path("network").read_text(encoding="utf-8-sig").strip():
        return
    env=dict(os.environ,SALMON_ADDR=ip+":8443",SALMON_KEY="key.pem",SALMON_CERT="cert.pem",
             SALMON_INBOX=str(root/"Inbox"),SALMON_TOKEN=Path("token").read_text())
    with open("server.log","ab") as log:
        return subprocess.Popen([str(root/"salmon.exe")],env=env,stderr=log,creationflags=subprocess.CREATE_NO_WINDOW)

def verify_startup(proc):
    from status import probe
    for attempt in range(6):
        if not proc or proc.poll() is not None:
            raise RuntimeError("server process exited")
        try:
            probe(root)
            return
        except OSError:
            if attempt==5:
                raise
            time.sleep(1)

def deploy(proc):
    proc.terminate()
    proc.wait()
    os.replace("salmon.exe","previous.exe")
    try:
        os.replace("next.exe","salmon.exe")
        proc=serve()
        verify_startup(proc)
        os.replace("pending","version")
        logging.info("deployed %s",Path("version").read_text())
    except Exception:
        if proc and proc.poll() is None:
            proc.terminate()
            proc.wait()
        os.replace("previous.exe","salmon.exe")
        Path("pending").unlink(missing_ok=True)
        proc=serve()
        logging.exception("deployment failed, rolled back")
    return proc

if __name__=="__main__":
    os.chdir(root)
    logging.basicConfig(filename="updates.log", level=logging.INFO, format="%(asctime)s %(message)s")
    import msvcrt
    lock=open("watch.lock","a+")
    msvcrt.locking(lock.fileno(),msvcrt.LK_NBLCK,1)
    proc=None
    check=0
    while True:
        try:
            if not proc or proc.poll() is not None:
                proc=serve()
            if time.time()>check:
                check=time.time()+300
                update()
            if Path("pending").exists() and proc and proc.poll() is None:
                if ps("Get-NetTCPConnection -LocalPort 8443 -State Established -ErrorAction SilentlyContinue | Select-Object -ExpandProperty LocalPort"):
                    time.sleep(10)
                    continue
                proc=deploy(proc)
        except Exception:
            logging.exception("update or startup failed")
        time.sleep(20)
