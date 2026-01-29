## `kubectl create service loadbalancer test-lb --tcp=80:8080 -n default`
Создание Kubernetes Serivce (kind: Sevice, type LoadBalancer)
## `kubectl create deploy echo --image=nginxdemos/hello -n default`
Создает Deployment - контроллер, который поддерживает ReplicaSet (нужное число подов)
## `kubectl expose deploy echo --port=8080 --target-port=80 --name=echo-svc -n default`
Создает Service^ который автоматически селектором "подъватит" Поды деплоймента "echo" (смотрит за лейблами) и будет слушать :8080, форвардить на Поды порт :80