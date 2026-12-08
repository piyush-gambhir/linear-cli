#!/usr/bin/env python3
"""Live end-to-end test of every linear command against a real workspace.

Everything it creates is tagged with RUN and removed at the end (issues, projects
and documents go to Linear's trash). Usage: scripts/live-test.py <linear-binary> [--keep]   (or: make live-test)
Runs as the current profile, or LIVE_PROFILE=<name>. It writes to that workspace.
"""
import json, os, subprocess, sys, tempfile, time, datetime, traceback

BIN = sys.argv[1]
KEEP = "--keep" in sys.argv
PROFILE = os.environ.get("LIVE_PROFILE", "")
RUN = "clitest-" + datetime.datetime.now().strftime("%m%d%H%M%S")
results = []          # (name, ok, detail)
cleanup = []          # (name, argv) run in reverse at the end
TMP = tempfile.mkdtemp(prefix="linear-live-")


def run(args, stdin=None, cwd=None, env=None, timeout=90):
    e = dict(os.environ, LINEAR_NO_UPDATE_NOTIFIER="1", LINEAR_NO_INPUT="1")
    for k in ("LINEAR_API_KEY", "LINEAR_ACCESS_TOKEN", "LINEAR_TEAM", "LINEAR_READ_ONLY"):
        e.pop(k, None)
    if env:
        e.update(env)
    if PROFILE and "--profile" not in args:
        args = ["--profile", PROFILE] + list(args)
    p = subprocess.run([BIN] + args, input=stdin, capture_output=True, text=True, cwd=cwd, env=e, timeout=timeout)
    return p.returncode, p.stdout, p.stderr


def check(name, args, expect_ok=True, want_json=True, stdin=None, cwd=None, env=None, predicate=None, contains=None):
    """Run a command, record pass/fail, return parsed JSON (or stdout)."""
    a = list(args) + (["-o", "json"] if want_json and "-o" not in args else [])
    try:
        code, out, err = run(a, stdin=stdin, cwd=cwd, env=env)
    except subprocess.TimeoutExpired:
        results.append((name, False, "timeout"))
        return None
    ok = (code == 0) == expect_ok
    data = out
    if ok and want_json and expect_ok:
        try:
            data = json.loads(out) if out.strip() else None
        except ValueError:
            ok, err = False, "stdout is not JSON: " + out[:200]
    if ok and contains is not None:
        hay = out + err
        for c in ([contains] if isinstance(contains, str) else contains):
            if c.lower() not in hay.lower():
                ok, err = False, f"output lacks {c!r}: {(out + err)[:300]}"
    if ok and predicate is not None:
        # Linear's lists can lag a write; re-run read commands a few times.
        reads = {"list", "mine", "issues", "comments", "attachments", "relations", "get", "search"}
        tries = 7 if (len(a) > 1 and (a[1] in reads or a[0] in reads)) else 1
        for t in range(tries):
            try:
                passed = predicate(data)
                if not passed:
                    err = "check failed on: " + json.dumps(data)[:400]
            except Exception as ex:  # noqa: BLE001
                passed, err = False, f"check raised {ex!r} on {str(data)[:300]}"
            if passed or t == tries - 1:
                ok = passed
                break
            time.sleep(2)
            code, out, err2 = run(a, stdin=stdin, cwd=cwd, env=env)
            try:
                data = json.loads(out) if want_json and out.strip() else out
            except ValueError:
                data = out
    detail = "" if ok else (err.strip() or out.strip())[:500] + f" [exit {code}]"
    results.append((name, ok, detail))
    print(("PASS " if ok else "FAIL ") + name + ("" if ok else "\n     " + detail.replace("\n", "\n     ")), flush=True)
    return data if ok else None


def first(x):
    if isinstance(x, list):
        return x[0] if x else None
    return x


def ident(x):
    x = first(x)
    return x and (x.get("identifier") or x.get("id"))


def later(name, argv):
    cleanup.append((name, argv))


def main():
    # ---------- read-only basics ----------
    check("version", ["version"], want_json=False, contains="linear version")
    me = check("whoami", ["whoami"], predicate=lambda d: d.get("id") and d.get("email"))
    st = check("auth status", ["auth", "status"], predicate=lambda d: d["source"] == "profile")
    oauth = st["auth_type"] == "oauth2"
    check("auth status --all", ["auth", "status", "--all"], predicate=lambda d: all(x["ok"] for x in d))
    check("auth list", ["auth", "list"], predicate=lambda d: any(p["current"] for p in d))
    check("auth token", ["auth", "token"], want_json=False, predicate=lambda s: len(s.strip()) > 20)
    check("auth token --header", ["auth", "token", "--header"], want_json=False,
          predicate=lambda s: s.startswith("Bearer ") if oauth else s.strip().startswith("lin_api_"))
    check("org", ["org"], predicate=lambda d: d.get("urlKey"))
    check("status", ["status"], predicate=lambda d: d["ok"] is True)
    check("config path", ["config", "path"], want_json=False, contains="config.yaml")
    check("config list", ["config", "list"])
    check("config get team", ["config", "get", "team"], want_json=False, contains=(st or {}).get("default_team") or "")
    check("commands resolve (write)", ["commands", "resolve", "--", "issue", "create", "-t", "x"], want_json=False, contains="write")
    check("commands resolve (read)", ["commands", "resolve", "--", "issue", "list"], want_json=False, contains="read")
    check("update --check", ["update", "--check"], want_json=False)
    check("table output", ["team", "list"], want_json=False, contains="KEY")
    check("yaml output", ["team", "list", "-o", "yaml"], want_json=False, contains="key:")

    teams = check("team list", ["team", "list"], predicate=lambda d: len(d) >= 1)
    team = (st or {}).get("default_team") or teams[0]["key"]
    check("team get", ["team", "get", team], predicate=lambda d: d["key"] == team)
    check("team members", ["team", "members", team], predicate=lambda d: len(d) >= 1)
    check("user list", ["user", "list"], predicate=lambda d: len(d) >= 1)
    check("user get @me", ["user", "get", "@me"], predicate=lambda d: d["id"] == me["id"])
    check("user get by email", ["user", "get", me["email"]], predicate=lambda d: d["id"] == me["id"])
    states = check("state list", ["state", "list"], predicate=lambda d: len(d) >= 3)
    check("state list --team", ["state", "list", "--team", team], predicate=lambda d: len(d) >= 3)
    check("label list", ["label", "list"])
    check("project list", ["project", "list"])
    check("project statuses", ["project", "statuses"], predicate=lambda d: any(x["type"] == "started" for x in d))
    
    check("initiative list", ["initiative", "list"])
    check("view list", ["view", "list"])
    check("notification list", ["notification", "list"])
    check("document list", ["document", "list"])
    if oauth:
        check("webhook list (no admin scope: hint)", ["webhook", "list"], expect_ok=False, want_json=False, contains="--scopes read,write,admin")
    else:
        check("webhook list", ["webhook", "list"])
    check("issue list", ["issue", "list"])
    check("issue list --all-teams", ["issue", "list", "--all-teams", "-n", "5"])
    check("issue mine", ["issue", "mine"])
    check("cycle list", ["cycle", "list"])
    check("not found is an error", ["issue", "get", team + "-999999"], expect_ok=False, want_json=False, contains="not found")

    # ---------- labels ----------
    lbl = check("label create (team)", ["label", "create", RUN, "--color", "#EB5757", "--description", "CLI live test"],
                predicate=lambda d: d["name"] == RUN)
    if lbl:
        later("label delete (team)", ["label", "delete", lbl["id"], "--yes"])
        check("label update", ["label", "update", lbl["id"], "--description", "updated"], predicate=lambda d: d["description"] == "updated")
    wlbl = check("label create (workspace)", ["label", "create", RUN + "-ws", "--workspace"], predicate=lambda d: d["name"] == RUN + "-ws")
    if wlbl:
        later("label delete (workspace)", ["label", "delete", wlbl["id"], "--yes"])
    check("label list --team-only", ["label", "list", "--team-only"], predicate=lambda d: any(l["name"] == RUN for l in d))
    check("label list --workspace-only", ["label", "list", "--workspace-only"], predicate=lambda d: any(l["name"] == RUN + "-ws" for l in d))

    # ---------- project / milestone ----------
    pname = "CLI test " + RUN
    target = (datetime.date.today() + datetime.timedelta(days=30)).isoformat()
    proj = check("project create", ["project", "create", "--name", pname, "--teams", team, "--lead", "@me",
                                    "--target", target, "--description", "Live test", "--priority", "high"],
                 predicate=lambda d: d["name"] == pname)
    if proj:
        later("project delete", ["project", "delete", proj["id"], "--yes"])
        check("project get by name", ["project", "get", pname], predicate=lambda d: d["id"] == proj["id"])
        check("project get by url", ["project", "get", proj["url"]], predicate=lambda d: d["id"] == proj["id"])
        check("project update", ["project", "update", pname, "--status", "started", "--content", "# Overview\nhello"],
              predicate=lambda d: d["id"] == proj["id"])
        check("project list --mine", ["project", "list", "--mine"], predicate=lambda d: any(p["id"] == proj["id"] for p in d))
        ms = check("milestone create", ["milestone", "create", "-p", pname, "--name", "M1", "--target", target],
                   predicate=lambda d: d["name"] == "M1")
        if ms:
            later("milestone delete", ["milestone", "delete", ms["id"], "--yes"])
            check("milestone update", ["milestone", "update", ms["id"], "--description", "first"], predicate=lambda d: d is not None)
        check("milestone list", ["milestone", "list", "-p", pname], predicate=lambda d: any(m["name"] == "M1" for m in d))
        check("project-update create", ["project-update", "create", pname, "--health", "onTrack", "-b", "All good " + RUN],
              predicate=lambda d: d is not None)
        check("project-update list", ["project-update", "list", pname], predicate=lambda d: len(d) >= 1)

    # ---------- issues ----------
    due = (datetime.date.today() + datetime.timedelta(days=7)).isoformat()
    args = ["issue", "create", "-t", RUN + " parent", "-d", "Body **markdown**", "--team", team, "--priority", "high",
            "-a", "@me", "--estimate", "2", "--due", due]
    if lbl:
        args += ["--label", RUN]
    if proj:
        args += ["--project", pname, "--milestone", "M1"]
    a = check("issue create (all fields)", args, predicate=lambda d: d["identifier"].startswith(team + "-"))
    A = ident(a)
    if not A:
        print("cannot continue without an issue"); return
    later("issue delete A", ["issue", "delete", A, "--yes"])
    check("issue create duplicate guard", args, predicate=lambda d: d["identifier"] == A)
    b = check("issue create sub-issue", ["issue", "create", "-t", RUN + " child", "--parent", A, "--team", team],
              predicate=lambda d: d["identifier"] != A)
    B = ident(b)
    if B:
        later("issue delete B", ["issue", "delete", B, "--yes"])
    c = check("issue create from stdin", ["issue", "create", "-t", RUN + " stdin", "-F", "-", "--team", team, "--state", "backlog"],
              stdin="from stdin\n")
    C = ident(c)
    if C:
        later("issue delete C", ["issue", "delete", C, "--yes"])
    num = A.split("-")[1]
    check("issue get", ["issue", "get", A], predicate=lambda d: d["identifier"] == A and "markdown" in d["description"]
          and d["assignee"]["id"] == me["id"] and d["priority"] == 2 and d["estimate"] == 2 and d["dueDate"] == due)
    check("issue get shows children", ["issue", "get", A], predicate=lambda d: B in json.dumps(d))
    check("issue get by number", ["issue", "get", num, "--team", team], predicate=lambda d: d["identifier"] == A)
    check("issue get by url", ["issue", "get", a["url"]], predicate=lambda d: d["identifier"] == A)
    check("issue url", ["issue", "url", A], want_json=False, contains="linear.app")
    branch = check("issue branch", ["issue", "branch", A], want_json=False, predicate=lambda s: A.lower() in s.lower())
    check("issue update", ["issue", "update", A, "-t", RUN + " parent (edited)", "--priority", "urgent", "--due", "none"]
          + (["--add-label", RUN + "-ws"] if wlbl else []),
          predicate=lambda d: d["priority"] == 1 and d.get("dueDate") is None)
    if lbl:
        check("issue update --remove-label", ["issue", "update", A, "--remove-label", RUN],
              predicate=lambda d: RUN not in [l["name"] for l in d["labels"]])
    check("issue assign none", ["issue", "assign", A, "none"], predicate=lambda d: not d.get("assignee"))
    check("issue assign @me", ["issue", "assign", A, "@me"], predicate=lambda d: d["assignee"]["id"] == me["id"])
    todo = next(x for x in states if x["type"] == "unstarted")
    check("issue move (state name)", ["issue", "move", A, todo["name"]], predicate=lambda d: d["state"]["name"] == todo["name"])
    check("issue move (state type)", ["issue", "move", A, "started"], predicate=lambda d: d["state"]["type"] == "started")
    check("issue start --assign", ["issue", "start", A, "--assign"], predicate=lambda d: d["state"]["type"] == "started")
    check("issue backlog", ["issue", "backlog", C or A], predicate=lambda d: d["state"]["type"] == "backlog")
    check("issue done", ["issue", "done", B or A], predicate=lambda d: d["state"]["type"] == "completed")
    check("issue cancel", ["issue", "cancel", C or A], predicate=lambda d: d["state"]["type"] == "canceled")
    check("issue list --label", ["issue", "list", "--label", RUN + "-ws", "--include-done"], predicate=lambda d: any(i["identifier"] == A for i in d))
    check("issue list --state started", ["issue", "list", "--state", "started"], predicate=lambda d: any(i["identifier"] == A for i in d))
    check("issue list default hides done", ["issue", "list", "--parent", A], predicate=lambda d: all(i["identifier"] != B for i in d))
    check("issue list --include-done", ["issue", "list", "--parent", A, "--include-done"], predicate=lambda d: any(i["identifier"] == B for i in d))
    check("issue list --created-since --creator", ["issue", "list", "--created-since", "1d", "--creator", "@me", "--include-done"],
          predicate=lambda d: any(i["identifier"] == A for i in d))
    check("issue list --filter", ["issue", "list", "--filter", json.dumps({"priority": {"eq": 1}})], predicate=lambda d: any(i["identifier"] == A for i in d))
    check("issue mine has A", ["issue", "mine"], predicate=lambda d: any(i["identifier"] == A for i in d))
    if proj:
        check("project issues", ["project", "issues", pname, "--include-done"], predicate=lambda d: any(i["identifier"] == A for i in d))
        check("issue list --project", ["issue", "list", "--project", pname], predicate=lambda d: any(i["identifier"] == A for i in d))
    found = None
    for _ in range(6):  # search index can lag a few seconds
        code, out, _ = run(["issue", "search", RUN, "--include-done", "-o", "json"])
        if code == 0 and A in out:
            found = True; break
        time.sleep(5)
    results.append(("issue search", bool(found), "" if found else "search never found the new issue"))
    print(("PASS " if found else "FAIL ") + "issue search")

    # comments
    cm = check("issue comment", ["issue", "comment", A, "-b", "First comment " + RUN], predicate=lambda d: d.get("id"))
    if cm:
        cid = cm["id"]
        check("comment get", ["comment", "get", cid], predicate=lambda d: RUN in d["body"])
        check("comment update", ["comment", "update", cid, "-b", "Edited " + RUN], predicate=lambda d: d["body"].startswith("Edited"))
        check("issue comment --reply-to", ["issue", "comment", A, "--reply-to", cid, "-b", "reply"], predicate=lambda d: d.get("id"))
        check("comment resolve", ["comment", "resolve", cid], predicate=lambda d: d.get("resolvedAt"))
        check("comment unresolve", ["comment", "unresolve", cid], predicate=lambda d: not d.get("resolvedAt"))
        check("issue comments", ["issue", "comments", A], predicate=lambda d: len(d) >= 2)
        check("issue get --comments", ["issue", "get", A, "--comments", "5"], predicate=lambda d: "Edited" in json.dumps(d))
        cm2 = check("issue comment from stdin", ["issue", "comment", A, "-F", "-"], stdin="stdin comment", predicate=lambda d: d.get("id"))
        if cm2:
            check("comment delete", ["comment", "delete", cm2["id"], "--yes"], predicate=lambda d: d["success"])

    # attachments
    fpath = os.path.join(TMP, "trace.txt")
    with open(fpath, "w") as f:
        f.write("hello from " + RUN + "\n")
    check("issue attach (upload)", ["issue", "attach", A, fpath], predicate=lambda d: d is not None)
    check("issue comment --attach", ["issue", "comment", A, "-b", "with file", "--attach", fpath], predicate=lambda d: "trace.txt" in json.dumps(d))
    check("issue link", ["issue", "link", A, "https://example.com/" + RUN, "--title", "Example"], predicate=lambda d: d is not None)
    atts = check("issue attachments", ["issue", "attachments", A], predicate=lambda d: len(d) >= 2)
    if atts:
        link = next((x for x in atts if RUN in (x.get("url") or "") and "example.com" in x.get("url", "")), None)
        if link:
            check("issue detach", ["issue", "detach", link["id"], "--yes"], predicate=lambda d: d["success"])

    # relations
    if B and C:
        check("issue relate", ["issue", "relate", A, "--blocks", C, "--related", B], predicate=lambda d: d is not None)
        rels = check("issue relations", ["issue", "relations", A], predicate=lambda d: len(d) >= 2)
        if rels:
            rid = first(rels)["id"]
            check("issue unrelate", ["issue", "unrelate", rid], predicate=lambda d: d["success"])

    # subscribe / archive
    check("issue unsubscribe", ["issue", "unsubscribe", A], predicate=lambda d: d["success"])
    check("issue subscribe", ["issue", "subscribe", A], predicate=lambda d: d["success"])
    if C:
        check("issue archive", ["issue", "archive", C], predicate=lambda d: d["success"])
        check("issue list --include-archived", ["issue", "list", "--include-archived", "--include-done", "--parent", A, "--all-teams"])
        check("issue unarchive", ["issue", "unarchive", C], predicate=lambda d: d["success"])

    # git branch detection
    if isinstance(branch, str) and branch.strip():
        repo = os.path.join(TMP, "repo")
        os.makedirs(repo)
        subprocess.run(["git", "init", "-q", "-b", branch.strip()], cwd=repo, check=True)
        subprocess.run(["git", "-c", "user.email=a@b", "-c", "user.name=t", "-c", "commit.gpgsign=false", "commit", "-q", "--allow-empty", "-m", "x"], cwd=repo, check=True)
        check("issue get from git branch", ["issue", "get"], cwd=repo, predicate=lambda d: d["identifier"] == A)
        check("issue url from git branch", ["issue", "url"], cwd=repo, want_json=False, contains=A)

    # documents
    if proj:
        doc = check("document create", ["document", "create", "--title", "Doc " + RUN, "-p", pname, "--content", "# Hello"],
                    predicate=lambda d: d.get("id"))
        if doc:
            later("document delete", ["document", "delete", doc["id"], "--yes"])
            check("document get", ["document", "get", doc["id"]], predicate=lambda d: "Hello" in d.get("content", ""))
            check("document update", ["document", "update", doc["id"], "--content", "# Changed"], predicate=lambda d: d is not None)
            check("document list --project", ["document", "list", "-p", pname], predicate=lambda d: any(x["id"] == doc["id"] for x in d))
            check("document list --query", ["document", "list", "--query", RUN], predicate=lambda d: any(x["id"] == doc["id"] for x in d))

    # raw GraphQL
    check("api query", ["api", "query { viewer { id } }"], predicate=lambda d: d["data"]["viewer"]["id"] == me["id"])
    check("api --var", ["api", "query($id: String!) { issue(id: $id) { identifier } }", "--var", "id=" + A],
          predicate=lambda d: d["data"]["issue"]["identifier"] == A)
    check("api --paginate", ["api", "query($first: Int, $after: String) { issues(first: $first, after: $after) { nodes { id } pageInfo { hasNextPage endCursor } } }",
                             "--paginate", "issues", "--limit", "3"], predicate=lambda d: len(d) <= 3 and len(d) >= 1)
    gql = os.path.join(TMP, "q.graphql")
    with open(gql, "w") as f:
        f.write("query { organization { name } }")
    check("api @file", ["api", "@" + gql], predicate=lambda d: d["data"]["organization"]["name"])
    check("api invalid query errors", ["api", "query { nope }"], expect_ok=False, want_json=False)

    # read-only
    check("read-only blocks issue create", ["--read-only", "issue", "create", "-t", "x"], expect_ok=False, want_json=False, contains="read-only")
    check("read-only blocks api mutation", ["--read-only", "api", "mutation { issueArchive(id: \"%s\") { success } }" % A],
          expect_ok=False, want_json=False, contains="read-only")
    check("read-only env allows reads", ["issue", "get", A], env={"LINEAR_READ_ONLY": "1"}, predicate=lambda d: d["identifier"] == A)
    check("--profile flag", ["--profile", st["profile"], "whoami"], predicate=lambda d: d["id"] == me["id"])
    check("unknown --profile errors", ["--profile", "nope-" + RUN, "whoami"], expect_ok=False, want_json=False, contains="nope-")
    check("JSON error under -o json", ["issue", "get", team + "-999999", "-o", "json"], expect_ok=False, want_json=False, contains='"error"')
    check("delete without --yes refused (no input)", ["issue", "delete", A], expect_ok=False, want_json=False, contains="--yes")

    # webhooks
    wh = None if oauth else check("webhook create", ["webhook", "create", "--url", "https://example.com/linear-cli/" + RUN, "--resource", "Issue",
                                  "--team", team, "--disabled"], predicate=lambda d: d.get("id"))
    if wh:
        later("webhook delete", ["webhook", "delete", wh["id"], "--yes"])
        check("webhook get", ["webhook", "get", wh["id"]], predicate=lambda d: RUN in d["url"])
        check("webhook update", ["webhook", "update", wh["id"], "--resource", "Issue", "--resource", "Comment", "--enabled=false"],
              predicate=lambda d: d is not None)

    # notifications (don't change real ones; check error path only)
    check("notification read bad id errors", ["notification", "read", "00000000-0000-0000-0000-000000000000"], expect_ok=False, want_json=False)

    # cycles / views / initiatives: exercise when the workspace has them
    teamd = check("team get (cycles?)", ["team", "get", team])
    if teamd and teamd.get("cyclesEnabled"):
        check("cycle get current", ["cycle", "get", "current"])
        check("cycle issues current", ["cycle", "issues", "current"])
    else:
        check("cycle get current (cycles off: clear error)", ["cycle", "get", "current"], expect_ok=False, want_json=False, contains="cycle")
    views = check("view list (again)", ["view", "list"])
    if views:
        check("view issues", ["view", "issues", views[0]["id"], "-n", "3"])
    inits = check("initiative list (again)", ["initiative", "list"])
    if inits:
        check("initiative get", ["initiative", "get", inits[0]["id"]])

    empty = check("project create (empty)", ["project", "create", "--name", pname + " empty", "--teams", team])
    if empty:
        later("project delete (empty)", ["project", "delete", empty["id"], "--yes"])
        check("project archive", ["project", "archive", empty["id"]], predicate=lambda d: d["success"])
        check("project unarchive", ["project", "unarchive", empty["id"]], predicate=lambda d: d["success"])


def finish():
    if not KEEP:
        print("\n--- cleanup ---")
        for name, argv in reversed(cleanup):
            code, out, err = run(argv)
            ok = code == 0
            results.append(("cleanup: " + name, ok, err.strip()[:300]))
            print(("PASS " if ok else "FAIL ") + "cleanup: " + name + ("" if ok else "\n     " + err.strip()[:300]))
    failed = [r for r in results if not r[1]]
    print(f"\n{len(results) - len(failed)}/{len(results)} passed ({RUN})")
    for n, _, d in failed:
        print(f"  FAIL {n}: {d[:300]}")
    sys.exit(1 if failed else 0)


try:
    main()
except Exception:  # noqa: BLE001
    traceback.print_exc()
    results.append(("harness", False, "harness crashed"))
finally:
    finish()
