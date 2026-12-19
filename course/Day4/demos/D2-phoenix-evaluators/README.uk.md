# День 4, демо 2 — Phoenix оцінює один хід

Запускали 2026-12-18 на Platform із типовим сховищем trace, Phoenix. English: [README.md](README.md).

**Запис:** [recording.gif](recording.gif), зроблений [VHS](https://github.com/charmbracelet/vhs) із [recording.tape](recording.tape). Щоб записати знову: `vhs recording.tape` у цій теці. Записано заново 2026-12-19 на тому самому кластері після оновлення версій (kagent `1.0.2`, Phoenix `23.1.0`); команди й вивід ті самі.

Platform ставить сім оцінювачів на проєкт Phoenix `kagent`: чотири — код, три — LLM-судді. Phoenix запускає їх на кожному новому span, що підходить під фільтр, і пише мітку на span. У класі це демо в браузері: один хід, потім вкладка Annotations на span відповіді. Запис показує те саме з термінала:

```bash
./evaluators.sh
./sampling.sh 1          # два судді оцінюють кожну відповідь
SID=$(task -s -d ../../../platform session-new AGENT=k8s-agent); echo $SID
task -s -d ../../../platform chat SESSION=$SID TASK="How many namespaces does this cluster have?"
./scores.sh $SID
./sampling.sh 0.1        # назад до однієї відповіді з десяти
```

| Скрипт | Що робить |
|---|---|
| `evaluators.sh` | друкує оцінювачі проєкту: ім'я, вид, sampling rate, на яких spans вони працюють |
| `sampling.sh RATE` | ставить sampling rate двом суддям на spans агентів (`answers_question`, `follows_instructions`) |
| `scores.sh SESSION_ID` | друкує оцінки на spans trace цієї Session; чекає, поки судді допишуть свої |

Чого очікувати: `answer_substance` і `session_turn_integrity` дорівнюють `true` на фінальній відповіді, `tool_call_failed` дорівнює `false` на виклику інструмента, `model_call_outcome` дорівнює `ok` на кожному виклику моделі в gateway, а з sampling 1 кожен суддя пише `yes` або `no` з поясненням.

Суддя робить один виклик моделі на кожну оцінену відповідь. Типове значення Platform — 0.1, одна відповідь із десяти; після демо поверніть його. Sampling rate зберігає Phoenix: синхронізація з Git його не змінює.

Ці скрипти читають лише Phoenix. Із Langfuse або Tempo як сховищем trace оцінювачів у списку немає.
