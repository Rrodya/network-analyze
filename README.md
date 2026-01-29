# network-analyze

CLI-утилита для быстрого анализа Kubernetes networking вокруг **Service**: какие backend pod'ы стоят за сервисом, какой статус у LoadBalancer, и какие **NetworkPolicy** могут влиять на трафик к этим pod'ам.

### Что умеет сейчас

- **Service info**: имя, namespace, тип (`ClusterIP` / `NodePort` / `LoadBalancer` / `ExternalName`)
- **LoadBalancer status** (если `type=LoadBalancer`): `service.status.loadBalancer.ingress[]` (IP/hostname) или `Pending`
- **Endpoints (через EndpointSlice)**:
  - готовые (Ready) / неготовые (Not Ready) endpoints
  - имя pod'а (если есть `targetRef`) и IP
- **NetworkPolicy (Ingress)**:
  - выводит политики, которые матчятся на backend pod'ы сервиса (через `service.spec.selector`)
  - краткая интерпретация: `DENY ALL` (если `ingress: []`) / `ALLOW ALL (rule: {})` / allow-list правила (`from`/`ports`)

### Установка и запуск

```bash
go build -o network-analyze .
./network-analyze --service-name web --namespace default
```

### Флаги

- **`--kubeconfig`**: путь до kubeconfig (по умолчанию `~/.kube/config`)
- **`--service-name`**: имя сервиса (если не задано — утилита просто листит сервисы)
- **`--namespace`**: namespace (по умолчанию `default` для режима `--service-name`)

### Пример вывода

```text
Service: web (ClusterIP)
Namespace: default
Type: ClusterIP

Endpoints:
  Ready pods: 1
    - web (10.244.0.5)
  Not ready pods: 0
NetworkPolicy: banning-all-trafic
  Ingress:
    From:
      IPBlock 111.11.0.0/16
      PodSelector: env=some 

    Port: 80
    From:
      IPBlock 172.17.0.0/16
      NamespaceSelector: project=myproject 
      PodSelector: env=prod 
```

### Важные оговорки (kind)

- **LoadBalancer в kind**: обычно будет `Pending`, потому что нет cloud provider. Для реального external IP нужен, например, **MetalLB**.
- **NetworkPolicy enforcement**: политики будут создаваться и читаться через API, но фактическая блокировка/разрешение трафика зависит от CNI. В `kind` по умолчанию часто нет поддержки NetworkPolicy (нужен Calico/Cilium).

### Полезные ссылки

- Kubernetes Service: `https://kubernetes.io/docs/concepts/services-networking/service/`
- EndpointSlices: `https://kubernetes.io/docs/concepts/services-networking/endpoint-slices/`
- NetworkPolicy: `https://kubernetes.io/docs/concepts/services-networking/network-policies/`
