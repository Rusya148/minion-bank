### Minion Bank — автоподнятие всей инфраструктуры одной командой (Ansible)

Этот плейбук разворачивает локальную dev-среду на одном узле: Docker-инфраструктура (Postgres, Kafka, Kafka UI, Vault, GitLab с Registry и Runner), кластер K3s, Argo CD и автодеплой всех сервисов из GitLab.

### Требования
- Ubuntu 22.04/24.04 с sudo-доступом
- Ресурсы: 4 CPU, 8+ GB RAM, 30+ GB диска
- Интернет-доступ к Docker Hub/образам (или локальному кэшу)

### Быстрый старт (чистая Ubuntu)
1) Установите зависимости и заберите репозиторий:
```bash
sudo apt update && sudo apt install -y ansible git curl
git clone https://<ваш-git>/<namespace>/minion-bank.git /home/$USER/minion-bank
```

2) Установите Ansible-коллекции:
```bash
ansible-galaxy collection install -r /home/$USER/minion-bank/ansible/collections/requirements.yml
```

3) Запустите плейбук:
```bash
cd /home/$USER/minion-bank/ansible
ansible-playbook -i inventory/hosts.ini site.yml
```

Ожидайте 10–20 минут: стартуют контейнеры, настраивается GitLab (группа/проекты/PAT/Runner), поднимается K3s и Argo CD, GitLab CI собирает образы и публикует их в локальный Registry, Argo CD синхронизирует приложения в кластер.

### Что делает плейбук
- Устанавливает Docker CE и docker compose plugin
- Поднимает через docker-compose:
  - Zookeeper, Kafka (с внешним listener’ом для K8s), Kafka UI
  - Postgres (инициализация баз/пользователей)
  - Vault (dev)
  - GitLab CE + встроенный Container Registry (HTTP на 5050), GitLab Runner (docker executor)
- Создаёт в GitLab группу `minion-bank` и проекты: `infrastructure`, `application`, `leverage`, `macroprudentialpolicy`, `decision`; генерирует PAT; пушит локальные исходники
- Ставит K3s, настраивает доверие к локальному Registry (insecure HTTP)
- Устанавливает Argo CD и создаёт `Application`, которое:
  - тянет Helm-чарты из GitLab,
  - использует образы из `http://<host>:5050/minion-bank/<service>:latest`,
  - прокидывает `POSTGRES_DSN` и `KAFKA_BROKERS=<host>:9092` (подключение к docker-compose),
  - синхронизирует namespace `minion-bank`.

### Переменные (inventory/group_vars/all.yml)
- `base_dir`: куда клонировать рабочие копии (по умолчанию `/opt/minion-bank`)
- `workspace_dir`: путь к вашему локальному рабочему каталогу (по умолчанию `/home/<user>/minion-bank`)
- `repo_infrastructure`, `repo_application`, `repo_leverage`, `repo_macro`, `repo_decision`: URL-ы GitLab
- `compose_project_name`: имя проекта docker compose (по умолчанию `infrastructure`)
- `deploy_services_docker`: `false` (режим «только K8s»; сервисы идут через Argo CD)

### Доступы и адреса
- GitLab: `http://<host>:8929`
  - учётные данные: `root` / `Minion123!`
- Registry (локальный, HTTP, insecure pull): `http://<host>:5050`
- Kafka UI: `http://<host>:8081`
- Vault (dev): `http://<host>:8200` (token: `root`)
- Kubernetes:
  - kubeconfig: `/etc/rancher/k3s/k3s.yaml`
  - Argo CD (порт‑форвард):
    ```bash
    KUBECONFIG=/etc/rancher/k3s/k3s.yaml kubectl -n argocd port-forward svc/argocd-server 8080:80
    # открывайте http://localhost:8080
    ```
    Username: admin
    Password:
    KUBECONFIG=/etc/rancher/k3s/k3s.yaml kubectl -n argocd get secret argocd-initial-admin-secret \      -o jsonpath="{.data.password}" | base64 -d; echo

### Проверка деплоя
```bash
KUBECONFIG=/etc/rancher/k3s/k3s.yaml kubectl get applications -n argocd
KUBECONFIG=/etc/rancher/k3s/k3s.yaml kubectl get pods -n minion-bank
```
Если поды ожидают образ (`ImagePullBackOff`) — дождитесь завершения GitLab CI (образы появятся в Registry, Argo CD сам пересинхронизирует).

Проброс порта приложения (пример для `application`):
```bash
KUBECONFIG=/etc/rancher/k3s/k3s.yaml kubectl -n minion-bank port-forward svc/application-application 8080:80
# затем http://localhost:8080
```

### CI/CD
- В каждом проекте есть `.gitlab-ci.yml`: Runner собирает Docker‑образ и пушит `:latest` в локальный Registry.
- Argo CD отслеживает чарты и тянет `:latest` образы из `http://<host>:5050`.
- Любой новый пуш в `main` запускает сборку и доставку.

### Повторный запуск
Плейбук идемпотентен — можно смело повторять:
```bash
cd /home/$USER/minion-bank/ansible
ansible-playbook -i inventory/hosts.ini site.yml
```

### Устранение неполадок
- K3s не готов/временно недоступен:
  ```bash
  sudo systemctl status k3s --no-pager
  sudo journalctl -u k3s --no-pager -n 200
  KUBECONFIG=/etc/rancher/k3s/k3s.yaml kubectl get nodes -o wide
  ```
- GitLab недоступен:
  ```bash
  docker logs infrastructure-gitlab-1 --tail=200
  ```
- Runner не регистрируется/не берёт джобы:
  ```bash
  docker ps | grep gitlab-runner
  ```
- `ImagePullBackOff` в K8s:
  - Подождите завершения GitLab CI (образы появятся в Registry).
  - Проверьте доступность `http://<host>:5050`.
- Kafka из K8s:
  - Используется внешний listener `PLAINTEXT://<host>:9092`, задаётся автоматически.

### Примечания
- Registry работает по HTTP (insecure) только для локального стенда.


  docker exec -i infrastructure-gitlab-1 bash -lc "gitlab-ctl reconfigure && gitlab-ctl restart"
  until curl -sf http://localhost:8929/-/health >/dev/null; do sleep 5; done


  
  docker exec -i infrastructure-postgres-1 psql -U postgres -d application           -c "GRANT USAGE, CREATE ON SCHEMA public TO app;"
  docker exec -i infrastructure-postgres-1 psql -U postgres -d leverage              -c "GRANT USAGE, CREATE ON SCHEMA public TO leverage;"
  docker exec -i infrastructure-postgres-1 psql -U postgres -d macro                 -c "GRANT USAGE, CREATE ON SCHEMA public TO macro;"
  docker exec -i infrastructure-postgres-1 psql -U postgres -d decision              -c "GRANT USAGE, CREATE ON SCHEMA public TO decision;"


  подключить куб конфиг
  mkdir -p ~/.kube
  sudo install -m 644 /etc/rancher/k3s/k3s.yaml ~/.kube/config
  sudo chown "$USER:$USER" ~/.kube/config
  export KUBECONFIG=~/.kube/config

  пробросить порт 
  kubectl -n minion-bank port-forward svc/minion-bank-application-application 8080:80


  остановка всего, без удаления данных
  ansible-playbook -i inventory/hosts.ini stop

  полная остановка и удаление

  ansible-playbook -i inventory/hosts.ini stop.yml -e remove_argocd=true -e compose_purge_volumes=true

  Отправьте запрос создания заявки:
- URL: `POST http://localhost:8080/api/v1/applications`
- Headers: `Content-Type: application/json`
- Body:
```json
{
  "applicant_id": "user-123",
  "income": 120000,
  "expenses": 45000,
  "amount_requested": 300000
}