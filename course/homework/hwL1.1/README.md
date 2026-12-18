## L1.1 — Cluster, ArgoCD and the Production install
## CLUSTER=platform REUSE=1 ./test-day1-install.sh
```
==> 0 preflight
  date: 2026-12-11 17:12:57 EET
  host: Linux 7.0.0-48-generic x86_64
  docker: server 29.10.1, 12 CPUs, 15896559616 bytes RAM
  kind: kind v0.34.0-alpha+b89bd211632684 go1.27.4 linux/amd64
  kubectl: Client Version: v1.36.3
  kagent CLI: {"build_date":"2026-11-12","git_commit":"558e3d7","kagent_version":"1.0.1"}
  OLLAMA_API_KEY: not set; ENV_FILE: none
  disk free: 7.4G
  PASS  0-preflight                  tools present; Docker 14 GiB
  WARN  0-kind-version               have v0.34.0-alpha+b89bd211632684, lock file says v0.33.0

==> 1 bootstrap (/home/sandbox/fwdays-ai-agents-course/agent-platform-course/course/platform/bootstrap/bootstrap.sh)
  INFO  1-bootstrap                  REUSE=1: bootstrap not run, testing the existing cluster
  INFO  1-kubernetes                 node v1.37.0
  PASS  1-podcert-apis               clustertrustbundles and podcertificaterequests are served
  PASS  1-proxy-arp                  net.ipv4.conf.all.proxy_arp=1 on every node

==> 2 ArgoCD sync (up to 1500s)
  PASS  2-sync                       26 Applications Synced and Healthy, 1s after the test started
  INFO  2-waves                      w-1: namespaces | w0: agentgateway-crds,cert-manager,cnpg-operator,gateway-api-crds,kagent-crds,keycloak-operator,metrics-server,substrate-crds | w1: clickhouse-operator,sso-secrets,substrate-bootstrap | w2: postgres,substrate-podcert | w3: keycloak,trust-bundle-gate | w4: substrate-atelet | w5: substrate | w6: agentgateway,kagent,observability | w7: agentgateway-routes,ingress,langfuse,otel-collector

==> 3 Agent Substrate
  PASS  3-ca-pools                   5 CA pools, the JWT pool and actor-id-ca-certs exist
  PASS  3-api-authentication         ConfigMap ate-api-authentication carries the cluster issuer
  PASS  3-trust-bundles              3 live pod-certificate trust bundles
  PASS  3-deploy-ate-api-server      available
  PASS  3-deploy-ate-controller      available
  PASS  3-deploy-ate-idp-server      available
  PASS  3-deploy-atenet-router       available
  PASS  3-deploy-atenet-egress       available
  PASS  3-deploy-k8s-credential-provider available
  PASS  3-deploy-rustfs              available
  PASS  3-atelet                     DaemonSet rolled out
  PASS  3-podcert-controller         available
  PASS  3-bucket                     Job rustfs-bucket-init completed (bucket ate-snapshots)
  INFO  3-atelet-owner               substrate-atelet:apps/DaemonSet:ate-system/atelet

==> 4 PostgreSQL on CloudNativePG
  PASS  4-cluster-kagent-pg          Cluster in healthy state
  PASS  4-cluster-substrate-pg       Cluster in healthy state
  PASS  4-cluster-keycloak-pg        Cluster in healthy state
  PASS  4-cluster-langfuse-pg        Cluster in healthy state
  PASS  4-connection-secrets         4 connection Secrets exist
  PASS  4-no-bundled-postgres        no bundled postgres pod (ADR-0005)

==> 5 kagent and agentgateway
  PASS  5-deploy-kagent-controller   available
  PASS  5-deploy-kagent-ui           available
  PASS  5-workerpool                 kagent-default has 1 ready worker(s)
  PASS  5-harnesses                  claude-default codex-default kagent-default 
  PASS  5-modelconfig                default-model-config calls http://agentgateway-proxy.agentgateway-system.svc.cluster.local/v1
  PASS  5-gateway                    Gateway agentgateway-proxy is Programmed
  PASS  5-backend                    AgentgatewayBackend llm is Accepted

==> 5b Keycloak, SSO and the UIs on http://<name>.localhost:8080
  PASS  5b-keycloak                  Keycloak is Ready
  PASS  5b-realm                     realm import is Done
  PASS  5b-ingress                   Gateway platform-ingress is Programmed
  PASS  5b-issuer                    http://keycloak.localhost:8080/realms/platform answers from the host
  PASS  5b-kagent-closed             kagent API without a session: HTTP 403
  PASS  5b-agentgateway-closed       agentgateway UI without a session: HTTP 302 to Keycloak
  PASS  5b-sso-kagent                signed in to the kagent UI as learner; the API answers with the session
  PASS  5b-sso-agentgateway          signed in to the agentgateway UI as learner
  PASS  5b-sso-argocd                ArgoCD through Dex and Keycloak: learner@platform.localhost, groups ["platform-admins"], sees 26 Applications
  PASS  5b-gitea                     the Platform repo is readable at gitea.localhost

==> 5c observability
  PASS  5c-collector                 OTel Collector available
  PASS  5c-langfuse-web              Langfuse web available
  PASS  5c-langfuse-worker           Langfuse worker available
  PASS  5c-langfuse-host             Langfuse answers at langfuse.localhost
  PASS  5c-gateway-tracing           AgentgatewayPolicy tracing Accepted
  INFO  5c-node-memory               node memory with Langfuse: 6628Mi

==> 6 test Agent (up to 900s for the golden snapshot)
  PASS  6-agent-ready                Agent e2e-hello Ready in 0s: ActorTemplate golden snapshot is ready
  PASS  6-session                    Session created; a Substrate Actor started from the golden snapshot
  INFO  6-provider                   model provider: anthropic, model claude-haiku-5-5
  PASS  6-chat                       reply contains PONG-DAY1 (model reached through agentgateway)
  PASS  6-trace                      Langfuse holds 23 gateway span(s) for /v1/chat/completions
  INFO  6-trace-agent                agent runtime spans in Langfuse: 21 (kagent runtime telemetry; not asserted)

==> 7 evidence
  PASS  7-pods                       every pod is Running or Completed
  INFO  7-footprint                  node memory 6.611GiB / 14.8GiB; Docker disk used (all containers) 120G
  INFO  7-duration                   41s from bootstrap to here

ledger: /tmp/day1-install-20261211-171257/results.txt
evidence: /tmp/day1-install-20261211-171257
PASS 50  FAIL 0  SKIP 0  WARN 1

cluster platform kept (context kind-platform)

```
## ArgoCD (all apps) screenshots evidence
![Alt text](argocd-all-apps-p1.png)
![Alt text](argocd-all-apps-p2.png)
![Alt text](argocd-all-apps-p3.png)