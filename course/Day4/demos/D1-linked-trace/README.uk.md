# День 4, демо 1 — знайти один зв'язаний trace

> Переклад з `README.md` (джерело: англійська).

Запускали 2026-12-14 на Platform з типовим сховищем trace — Phoenix.

**Запис:** [recording.gif](recording.gif), зроблений [VHS](https://github.com/charmbracelet/vhs) з [recording.tape](recording.tape). Щоб записати знову: `vhs recording.tape` у цій теці. Записано заново 2026-12-19 на тому самому кластері після оновлення версій (kagent `1.0.2`, Phoenix `23.1.0`); команди й вивід ті самі.

На занятті це демо — браузер: один хід, далі trace в UI сховища. Запис показує те саме з термінала:

```bash
SID=$(task -s -d ../../../platform session-new AGENT=k8s-agent); echo $SID
task -s -d ../../../platform chat SESSION=$SID TASK="What is 17 plus 25?"
./trace.sh $SID
```

`trace.sh` питає в Phoenix trace цієї Session і друкує його spans за порядком. Один trace містить запит A2A, `invoke_agent`, пошук інструментів агентом, `generate_content`, `POST /v1/chat/completions` від gateway і виклик до провайдера моделі. Якщо сховище trace — Langfuse, шукайте ту саму Session у його UI; цей скрипт читає лише Phoenix.
