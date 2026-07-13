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
  
## 事前準備
  
### 1. AWS CLIコマンドのインストール
  
AWS開発では、AWS CLIコマンドを利用します。  
パッケージ管理に「Homebrew」を利用している場合は、以下のコマンドでインストール可能です。
  
```
brew install awscli
```
  
> ※インストール後、コマンド「aws --version」でパスが通っていることを確認して下さい。
  
### 2. ローカル用のAWS CLIのコンフィグ設定
  
AWS CLIコマンドのインストール後、以下のコマンドを実行し、
ローカル用のコンフィング設定を追加します。  
  
```
aws configure --profile local
```
  
コマンド実行後、AWS Access Key IDに「test」、AWS Secret Access Keyに「test」、  
Default region nameに「ap-northeast-1」、Default output formatに「json」のようにダミー値を設定して下さい。
  
```
AWS Access Key ID [None]: test
AWS Secret Access Key [None]: test
Default region name [None]: ap-northeast-1
Default output format [None]: json
```
  
### 3. ローカル用のAWS CLIコマンドのエイリアス設定
  
次にローカル用のAWS CLIコマンドのエイリアスを設定しておくため、  
テキストエディタなどでターミナルの設定ファイル「.zshrc」を開き、
以下の設定を追加して下さい。  
  
```
・・・

# ローカル用のAWS CLIコマンドのエイリアス
alias aws-local='aws --profile local --endpoint-url=http://localhost:4566'

・・・
```
  
ファイル「.zshrc」修正後、以下のコマンドを実行し、変更内容を反映して下さい。
  
```
source ~/.zshrc
```
  
> ※またはターミナルを再起動でも可能
  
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
  
## FlociにデプロイしたLambdaを試すコマンド
  
### 1. event-lambda用
  
FlociにデプロイしたLambdaを直接実行したい場合、
以下のように「lambda invoke」コマンドを利用してデータ送信して下さい。
  
```
aws-local lambda invoke \
--function-name event \
--cli-binary-format raw-in-base64-out \
--payload '{"Records":[{"body":"{\"eventType\":\"LogOutput\",\"message\":\"Hello World !!\"}"}]}' \
/dev/null
```
  
### 2. api-lambda用
  
#### 2-1. Lambda Function URLを試す場合
  
Lambda Function URLを作成後に試したい場合、ログに出力される「Function URL」を利用し、  
以下のようなcurlコマンドを実行して試せます。  
  
```
curl -v http://fc838810b69534b7adf685b03c3be369.lambda-url.ap-northeast-1.localhost:4566/api/v1/hello
```
  
#### 2-2. API Gatewayを試す場合
  
API Gatewayを作成後に試したい場合、ログに出力される「URL」を利用し、  
以下のようなcurlコマンドを実行して試せます。  
  
```
curl -v \
--aws-sigv4 'aws:amz:ap-northeast-1:execute-api' \
--user 'test:test' \
'http://localhost:4566/execute-api/588397df6a/$default/api/v1/hello'
```
  
> ※API GatewayのAPIを実行する場合、AWS署名を付けてリクエストを送信する必要があるため、「--aws-sigv4 'aws:amz:ap-northeast-1:execute-api'」や「--user 'test:test'」を付けてリクエスト送信する必要があります。
  
<br/>

## 参考記事  
[・Go言語（Golang）とFloci（フローシー）を使ったAWS Lambda開発入門](https://golang.tomoyuki65.com/golang-floci-aws-lambda)  
  