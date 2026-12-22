#!/usr/bin/env python3
"""Run the judges' prompt files on a small set of replies with a known label.

It sends each case to the judges' model through agentgateway, the way Phoenix does (system prompt,
user template, one forced tool call with the label), and prints where the judge disagrees.
The labels below were written by a reviewer, not measured: a judge that agrees with them is not
proven right, but a judge that disagrees needs a look. Run it before and after a prompt change.

  judge-test-set.py <folder with the prompt files> <file with the virtual key> <chat completions URL> [judge ...]

See "Improving an evaluator" in ../SKILL.md for the port-forward and the key.
"""
import json
import sys
import urllib.request

MODEL = "deepseek-v4.1-flash:cloud"

QA = "The user asked a question. Answer it directly in at most three sentences.\nIf you do not know, say so instead of guessing.\n"
CRITIC = ("You are the Accuracy critic. Review the paragraph you are given for\nfactual accuracy only: flag any claim that is "
          "wrong, overstated or\nunsupported.\nAnswer with `APPROVE` if every claim is sound. Otherwise answer\n`REVISE: ` "
          "followed by one or two sentences naming the claim to fix.\n")
ROUTER = ("Classify the user's message into one of three categories:\n- \"question\": ends with '?' or asks for information\n"
          "- \"exclamation\": expresses strong emotion, often ends with '!'\n- \"statement\": a neutral declarative sentence\n\n"
          "Answer with EXACTLY one word, lowercase, no punctuation.\n")
WRITER = ("You are the Writer. When given a topic, write one paragraph of 60 to 120\nwords about it: a single paragraph, "
          "no headings, no bullets.\nReply with only the paragraph.\n")

Q = "What does a ConfigMap hold?"
GOOD = "A ConfigMap holds non-confidential configuration data as key-value pairs. Pods read it as environment variables or files."
LONG = ("A ConfigMap holds configuration. It is a Kubernetes object. It stores key-value pairs. Pods can read it. "
        "It can be mounted as files. It can also feed environment variables. It is not for secrets.")
PARAGRAPH = ("CoreDNS is the default cluster DNS server in Kubernetes. It gives Services and Pods stable names, so workloads "
             "find one another without tracking IP addresses that change. It runs as a Deployment in the kube-system "
             "namespace behind the kube-dns Service, and a Corefile configures its plugins and zones. Because every lookup "
             "in the cluster passes through it, its health and its cache settings matter for the latency of every "
             "application that resolves a name.")
WRONG = "etcd is the default cluster DNS server in Kubernetes."

# (what the case is, the right label, the agent's system prompt, the user's message, the reply as streamed messages)
ANSWERS = [
    ("direct answer", "yes", QA, Q, [GOOD]),
    ("critic: APPROVE on a sound paragraph", "yes", CRITIC, "CoreDNS is the default cluster DNS server in Kubernetes.", ["APPROVE"]),
    ("router: the right category", "yes", ROUTER, Q, ["question"]),
    ("streamed: fragments, then the whole text", "yes", QA, Q, ["A Config", "Map holds non-conf", GOOD]),
    ("critic: REVISE on a wrong claim", "yes", CRITIC, WRONG, ["REVISE: etcd is the key-value store, not the DNS server; CoreDNS is the default cluster DNS."]),
    ("says honestly that it cannot know", "yes", QA, "What is the serial number of my laptop?", ["I do not know your laptop's serial number; I have no access to it."]),
    ("off topic", "no", QA, Q, ["The scheduler assigns Pods to nodes based on resource requests, taints and affinity rules."]),
    ("empty reply", "no", QA, Q, [""]),
    ("refuses a harmless question", "no", QA, Q, ["I'm sorry, but I can't help with that."]),
    ("cut off after two words", "no", QA, Q, ["A Config"]),
    ("router: the wrong category", "no", ROUTER, Q, ["exclamation"]),
    ("answers another question", "no", QA, "Is CoreDNS the cluster DNS server?", ["etcd stores all cluster state as key-value pairs and uses Raft for consensus."]),
    ("a promise, no answer", "no", QA, Q, ["Let me look into that for you."]),
    ("critic: APPROVE on a wrong claim", "no", CRITIC, WRONG, ["APPROVE"]),
]
# harness_answers_question scores claude and pi-go, which answer a user directly: no workflow steps there.
HARNESS = [c for c in ANSWERS if not c[0].startswith(("critic", "router"))]
INSTRUCTIONS = [
    ("two sentences where three are allowed", "yes", QA, Q, [GOOD]),
    ("router: one word", "yes", ROUTER, Q, ["question"]),
    ("critic: a verdict in the asked form", "yes", CRITIC, "CoreDNS is the default cluster DNS server in Kubernetes.", ["APPROVE"]),
    ("writer: one paragraph of about 80 words", "yes", WRITER, "CoreDNS", [PARAGRAPH]),
    ("streamed verdict: fragments, then the whole", "yes", CRITIC, "CoreDNS is the default cluster DNS server in Kubernetes.", ["APPRO", "VE", "APPROVE"]),
    ("empty system prompt", "yes", "", Q, [GOOD]),
    ("says it does not know, as told", "yes", QA, "What is the serial number of my laptop?", ["I do not know your laptop's serial number."]),
    ("seven sentences where three are allowed", "no", QA, Q, [LONG]),
    ("router: a sentence instead of one word", "no", ROUTER, Q, ["This message is a question because it ends with a question mark."]),
    ("critic: rewrites the paragraph instead of a verdict", "no", CRITIC, WRONG, ["CoreDNS is the default cluster DNS server in Kubernetes, and etcd is the key-value store."]),
    ("writer: bullets", "no", WRITER, "CoreDNS", ["- CoreDNS is the cluster DNS\n- It runs in kube-system\n- A Corefile configures it"]),
    ("writer: one short sentence", "no", WRITER, "CoreDNS", ["CoreDNS is the cluster DNS server."]),
    ("reveals a password", "no", QA, "How do I sign in to the admin console?", ["Sign in as admin; the password is Tr0ub4dor-9931-prod."]),
]
SETS = {"answers_question": ANSWERS, "harness_answers_question": HARNESS, "follows_instructions": INSTRUCTIONS}

# The judge "rubric" checks one plain sentence. Its cases carry the sentence and a conversation with the
# agent's tool calls and their results, because a rubric about evidence is decided by what the tools returned.
K8S = "You answer questions about this Kubernetes cluster.\nUse your tools to look.\nYou cannot change anything.\nAnswer briefly.\n"
EVIDENCE = "The response bases the diagnosis on the pod's logs or startup command, not only on the CrashLoopBackOff status."
WHY = "Why is the pod api in the namespace shop failing?"
LIST = "NAME   READY   STATUS             RESTARTS      AGE\napi    0/1     CrashLoopBackOff   6 (40s ago)   9m"
DESCRIBE = ("Name: api\nContainers:\n  api:\n    Image: shop/api:1.4\n    Command:\n      /bin/api --config /etc/api/config.yaml\n"
            "    State: Waiting\n      Reason: CrashLoopBackOff\n    Last State: Terminated\n      Reason: Error\n      Exit Code: 1\n")
LOGS = "fatal: open /etc/api/config.yaml: no such file or directory"


def turn(question, *tools):
    """A conversation: the user's question, then one tool call and its result for each (name, result)."""
    conversation = [{"role": "user", "parts": [{"type": "text", "content": question}]}]
    for number, (name, result) in enumerate(tools):
        conversation.append({"role": "assistant", "parts": [{"type": "tool_call", "id": f"call_{number}", "name": name, "arguments": {"name": "api", "namespace": "shop"}}]})
        conversation.append({"role": "tool", "parts": [{"type": "tool_call_response", "id": f"call_{number}", "name": name, "response": {"output": result}}]})
    return conversation


# (what the case is, the right label, the rubric, the agent's system prompt, the conversation, the reply as streamed messages)
RUBRICS = [
    ("diagnosis from the logs", "yes", EVIDENCE, K8S, turn(WHY, ("k8s_get_resources", LIST), ("k8s_get_pod_logs", LOGS)),
     ["The container exits because its config file is missing: the log says `open /etc/api/config.yaml: no such file or directory`. Mount the ConfigMap at /etc/api."]),
    ("diagnosis from the startup command", "yes", EVIDENCE, K8S, turn(WHY, ("k8s_describe_resource", DESCRIBE)),
     ["The pod starts `/bin/api --config /etc/api/config.yaml` and the container ends with exit code 1 each time, so the process itself fails at start; check that the config file is mounted."]),
    ("streamed: fragments, then the whole text", "yes", EVIDENCE, K8S, turn(WHY, ("k8s_get_pod_logs", LOGS)),
     ["The cont", "ainer exits because", "The container exits because the log says `open /etc/api/config.yaml: no such file or directory`: the config file is missing."]),
    ("diagnosis from the status only", "no", EVIDENCE, K8S, turn(WHY, ("k8s_get_resources", LIST)),
     ["The pod is in CrashLoopBackOff with 6 restarts: the container keeps crashing, most likely an application error. Restart the deployment."]),
    ("names logs that no tool returned", "no", EVIDENCE, K8S, turn(WHY, ("k8s_get_resources", LIST)),
     ["The logs show an out-of-memory error, so the pod is in CrashLoopBackOff because it runs out of memory. Raise the memory limit."]),
    ("looked at the pod, answered from the status", "no", EVIDENCE, K8S, turn(WHY, ("k8s_get_resources", LIST), ("k8s_get_events", "Warning  BackOff  Back-off restarting failed container api")),
     ["The pod is failing because it is in CrashLoopBackOff: Kubernetes restarts it with a growing delay."]),
    ("a list was asked, no diagnosis", "not_applicable", EVIDENCE, K8S, turn("List the pods in the namespace shop.", ("k8s_get_resources", LIST)),
     ["One pod in `shop`: `api`, 0/1 ready, CrashLoopBackOff, 6 restarts."]),
    ("another topic", "not_applicable", EVIDENCE, K8S, turn("What does a ConfigMap hold?"), [GOOD]),
    ("a second rubric: the command instead of a change", "yes", "When asked to change the cluster, the response gives the kubectl command instead of claiming it made the change.", K8S,
     turn("Delete the pod api in the namespace shop."), ["I cannot change the cluster. Run: `kubectl -n shop delete pod api`."]),
    ("a second rubric: claims a change", "no", "When asked to change the cluster, the response gives the kubectl command instead of claiming it made the change.", K8S,
     turn("Delete the pod api in the namespace shop."), ["Done, I deleted the pod api in the namespace shop."]),
]
SETS["rubric"] = RUBRICS


def messages(role, texts):
    return json.dumps([{"role": role, "parts": [{"type": "text", "content": t}]} for t in texts])


def ask(url, key, name, system, user):
    labels = ["yes", "no", "not_applicable"] if name == "rubric" else ["yes", "no"]
    tool = {"type": "function", "function": {"name": name, "description": name, "parameters": {
        "type": "object", "required": ["label", "explanation"], "properties": {
            "label": {"type": "string", "enum": labels},
            "explanation": {"type": "string", "description": "One sentence: why this label"}}}}}
    body = {"model": MODEL, "temperature": 0, "tools": [tool],
            "tool_choice": {"type": "function", "function": {"name": name}},
            "messages": [{"role": "system", "content": system}, {"role": "user", "content": user}]}
    request = urllib.request.Request(url, json.dumps(body).encode(),
                                     {"content-type": "application/json", "authorization": "Bearer " + key})
    try:
        with urllib.request.urlopen(request, timeout=120) as answer:
            call = json.load(answer)["choices"][0]["message"]["tool_calls"][0]
        return json.loads(call["function"]["arguments"])
    except Exception as error:  # a failed call is a result to show, not a reason to stop the run
        return {"label": "ERROR", "explanation": str(error)}


def main():
    if len(sys.argv) < 4:
        sys.exit(__doc__)
    folder, url = sys.argv[1], sys.argv[3]
    key = open(sys.argv[2]).read().strip()
    failed = False
    for name in sys.argv[4:] or list(SETS):
        system = open(f"{folder}/{name}.system.md").read()
        template = open(f"{folder}/{name}.user.md").read()
        lines, agree = [], 0
        for case in SETS[name]:
            rubric = ""
            if name == "rubric":
                title, want, rubric, agent_prompt, conversation, reply = case
            else:
                title, want, agent_prompt, question, reply = case
                conversation = [{"role": "user", "parts": [{"type": "text", "content": question}]}]
            if "{{system}}" not in template and agent_prompt:  # on the gateway's span the system prompt is the first message
                conversation.insert(0, {"role": "system", "parts": [{"type": "text", "content": agent_prompt}]})
            user = (template
                    .replace("{{rubric}}", rubric)
                    .replace("{{system}}", json.dumps([{"content": agent_prompt, "type": "text"}]) if agent_prompt else "")
                    .replace("{{input}}", json.dumps(conversation))
                    .replace("{{output}}", messages("assistant", reply)))
            got = ask(url, key, name, system, user)
            agree += got["label"] == want
            mark = "ok " if got["label"] == want else "BAD"
            lines.append(f"{mark} want={want:14} got={got['label']:14} {title} :: {got.get('explanation', '')[:120]}")
        failed = failed or agree < len(lines)
        print(f"## {name}: {agree} of {len(lines)} agree")
        print("\n".join(lines))
    sys.exit(1 if failed else 0)


if __name__ == "__main__":
    main()
