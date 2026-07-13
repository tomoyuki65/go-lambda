# Go言語とFlociによるAWS Lambda開発入門
  
Go言語（Golang）とFloci（フローシー）を使い、
AWS Lambdaを開発するためのサンプルです。
  
<br/>
  
## 動作要件
  
- Go: 1.26.5
- Echo: v5.2.1
- golangci-lint: v2.12.2
- go.uber.org/mock/mockgen: v0.6.0
- Floci: latest（currently >= 1.5.31）
  
<br/>
  
## ローカル開発環境構築
  
### 1. 環境変数ファイルをリネーム
  
```
cp ./.env.example ./.env
```  

### 2. Dockerコンテナのビルド
  
```
docker compose build --no-cache
```
  
### 3. Dockerコンテナの起動
  
#### 3-1. 通常起動
  
```
docker compose up -d
```
  
---
  
#### 3-2. api-lambdaをローカルサーバーで起動
  
```
make start-server-api-lambda
```
  
---
  
### 4. コンテナの停止・削除
  
```
docker compose down
```  
> ※ボリュームも合わせて削除したい場合は、オプション「-v」を付けて実行して下さい。（例：docker compose down -v）  
  
<br>
  
## mockgenでインターフェース定義からモック用のコードを生成するコマンド
  
リポジトリなどテストコードでモック化が必要な場合、
mockgenを利用してインターフェース定義からモック用のコード生成が可能です。
  
mockgenを利用したい場合、以下のコマンドを参考に
「-source」、「-destination」、「-package」を指定して実行して下さい。
  
```
docker compose run --rm go-lambda \
  mockgen \
    -source=./api-lambda/internal/usecase/hello/hello.go \
    -destination=./api-lambda/internal/usecase/hello/mock_hello/mock_hello.go \
    -package=mock_hello \
    -imports=echo=github.com/labstack/echo/v5
```
  
<br/>
  
## コード修正後に使うコマンド
  
### 1. event-lambda用
  
#### 1-1. go.modの修正
  
```
make go-mod-tidy-event-lambda
```
  
---
  
#### 1-2. フォーマット修正
  
```
make fmt-event-lambda
```
  
---
  
#### 1-3. 静的コード解析
  
```
make lint-event-lambda
```
  
---
  
#### 1-4. テストコード実行
  
```
make test-event-lambda
```
  
---
  
### 2. api-lambda用
  
#### 1-1. go.modの修正
  
```
make go-mod-tidy-api-lambda
```
  
---
  
#### 1-2. フォーマット修正
  
```
make fmt-api-lambda
```
  
---
  
#### 1-3. 静的コード解析
  
```
make lint-api-lambda
```
  
---
  
#### 1-4. テストコード実行
  
・ユニットテスト実行
```
make test-unit-api-lambda
```
  
・インテグレーションテスト実行
```
make test-integration-api-lambda
```
  
---
  
<br/>
  
## Flociへのデプロイ用コマンド
  
### 1. event-lambda用
  
#### 1-1. Goコードのビルド
  
```
make build-event-lambda
```
  
---
  
#### 1-2. Flociへのデプロイ（初回のみ）
  
```
make deploy-local-event-lambda
```
  
---
  
#### 1-3. Flociへの再デプロイ
  
```
make update-local-event-lambda
```
  
---
  
### 2. api-lambda用
  
#### 1-1. Goコードのビルド
  
```
make build-api-lambda
```
  
---
  
#### 1-2. Flociへのデプロイ（初回のみ）
  
```
make deploy-local-api-lambda
```
  
---
  
#### 1-3. Flociへの再デプロイ
  
```
make update-local-api-lambda
```
  
---
  
#### 1-4. Lambda Function URLの作成
  
```
make create-local-func-url-api-lambda
```
  
---
  
#### 1-5. Lambda Function URLの削除
  
```
make cdelete-local-func-url-api-lambda
```
  
> ※削除後はDockerコンテナの再起動をして下さい。（docker compose restart）
  
---
  
#### 1-6. API Gatewayの作成
  
```
make create-local-apigateway-api-lambda
```
  
---
  
<br/>
  
## 参考記事  
[・Go言語（Golang）とFloci（フローシー）を使ったAWS Lambda開発入門](https://golang.tomoyuki65.com/golang-floci-aws-lambda)  
  