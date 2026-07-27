# Go + Graphql

## セットアップ方法
```bash
go run server.go
# localhost:8080/，が立ち上がる
```

## スキーマの更新方法
```bash
go run github.com/99designs/gqlgen generate
```

## 動作確認
サーバーを起動したら，ブラウザで `http://localhost:8080/` にアクセスします．
GraphQL Playground が表示されるので，左側のエディタにクエリを書いて実行します．

### Todo 一覧と User を取得する
```graphql
query {
  todos {
    id
    text
    done
    user {
      id
      name
    }
  }

  user(id: "1") {
    id
    name
  }
}
```

### Todo を作成する
```graphql
mutation {
  createTodo(input: { text: "GraphQLを学ぶ", userId: "1" }) {
    id
    text
    done
    user {
      id
      name
    }
  }
}
```

### curl で実行する
```bash
curl -X POST http://localhost:8080/query \
  -H 'Content-Type: application/json' \
  -d '{"query":"query { todos { id text done user { id name } } }"}'
```

実行結果の例です．

```json
{
  "data": {
    "todos": [
      {
        "id": "1",
        "text": "Learn GraphQL basics",
        "done": false,
        "user": {
          "id": "1",
          "name": "Taro"
        }
      }
    ]
  }
}
```

存在しない User ID を指定するとエラーになります．

```graphql
query {
  user(id: "999") {
    id
    name
  }
}
```

```json
{
  "errors": [
    {
      "message": "user \"999\" not found"
    }
  ],
  "data": null
}
```
