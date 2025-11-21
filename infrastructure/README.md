# infrastructure

Содержит:
- Базовый Helm library chart в `charts/base`
- Шаблоны CI в `ci-templates`
- `docker-compose` для локальной разработки
- Отдельные Argo CD Applications по одному на сервис

Дополнительно:
- В `docker-compose.yml` добавлен self-hosted GitLab CE (HTTP: 8929, SSH: 2222). Первый подъём может занять 5–10 минут.

ArgoCD:
- Для каждого сервиса есть отдельный Application:
  - `minion-bank-application`
  - `minion-bank-leverage`
  - `minion-bank-macroprudentialpolicy`
  - `minion-bank-decision`
  Для каждого используется свой values-override из этого репозитория.

CI:
- Сервисы подключают шаблоны через GitLab `include` из этого репозитория.


CI/CD переменные (GitLab → Settings → CI/CD → Variables):
- Обязательные для deploy job (Argo CD):
  - `ARGOCD_USERNAME` — `admin`
  - `ARGOCD_PASSWORD` — пароль из Kubernetes секрета:
    - получить: `kubectl -n argocd get secret argocd-initial-admin-secret -o jsonpath='{.data.password}' | base64 -d`
  - `ARGOCD_SERVER` — можно не задавать; по умолчанию берётся `${CI_SERVER_HOST}:30080`
  - `ARGOCD_APP` — можно не задавать; по умолчанию шаблон синхронизирует `minion-bank-${CI_PROJECT_NAME}`
- Рекомендации:
  - Включить флаги Masked/Protected для чувствительных значений.
  - Для docker login в шаблоне используется `CI_JOB_TOKEN`; дополнительных переменных не требуется.


