# MOCK BACKEND

## QUICK START

```sh:
# 1. db.json 作成
echo '[{"id":1,"name":"system1"}]' > db.json

# 2. サーバー起動（自動リロード）
air

# 3. ブラウザ/Frontend で確認
curl http://localhost:8080/apiv1/systems
```

## HELP

### ENDPOINTS

    GET /apiv1/systems → db.json を返す

### CONFIG

    -d, --db-path → JSONファイルパス

    -p, --port → リスニングポート

### DEVELOPMENT

    *.go, *.json 変更で 自動再起動（air）

```sh:
go run main.go -h
Start a simple JSON mock backend server

Usage:
  mock-backend [flags]

Flags:
  -d, --db-path string   path to db.json (default "./db.json")
  -h, --help             help for mock-backend
  -p, --port string      port to listen (default "8080")

```
