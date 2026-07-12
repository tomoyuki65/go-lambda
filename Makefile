.PHONY: \
	go-mod-tidy-event-lambda fmt-event-lambda lint-event-lambda test-event-lambda \
		build-event-lambda deploy-local-event-lambda update-local-event-lambda　\
	go-mod-tidy-api-lambda fmt-api-lambda lint-api-lambda test-unit-api-lambda test-integration-api-lambda \
		start-server-api-lambda \
		build-api-lambda deploy-local-api-lambda update-local-api-lambda \
		create-local-func-url-api-lambda delete-local-func-url-api-lambda \
		create-local-apigateway-api-lambda

# ローカル環境用のawsコマンドの変数定義
AWS_LOCAL := aws --profile local --endpoint-url=http://localhost:4566

# =====================
# event-lambda用の定義
# =====================
# go.mod更新
go-mod-tidy-event-lambda:
	docker compose run --rm go-lambda go -C ./event-lambda mod tidy

# フォーマット修正
fmt-event-lambda:
	docker compose run --rm go-lambda \
		sh -c 'cd event-lambda && golangci-lint fmt -v ./...'

# lint実行
lint-event-lambda:
	docker compose run --rm go-lambda \
		sh -c 'cd event-lambda && golangci-lint run -v ./...'

# unitテスト実行
test-event-lambda:
	docker compose run --rm go-lambda \
		env ENV=testing \
		go -C ./event-lambda test -v -cover -tags=unit \
			$$(docker compose run --rm go-lambda env ENV=testing go -C ./event-lambda list -f '{{if or .TestGoFiles .XTestGoFiles}}{{.ImportPath}}{{end}}' -tags=unit ./...)

# ビルド
build-event-lambda:
	docker compose run --rm \
		-e GOOS=linux \
		-e GOARCH=amd64 \
		-e CGO_ENABLED=0 \
		go-lambda \
		go -C ./event-lambda build -tags lambda.norpc -o bootstrap main.go

	docker compose run --rm go-lambda \
		zip -j event-lambda/function.zip event-lambda/bootstrap

# ローカル環境にデプロイ
deploy-local-event-lambda:
	$(AWS_LOCAL) iam create-role \
		--role-name event-lambda-role \
		--assume-role-policy-document \
			'{}'

	$(AWS_LOCAL) iam create-policy \
		--policy-name event-lambda-policy \
		--policy-document \
			'{"Version":"2012-10-17","Statement":[]}'

	$(AWS_LOCAL) iam attach-role-policy \
		--role-name event-lambda-role \
		--policy-arn arn:aws:iam::000000000000:policy/event-lambda-policy

	$(AWS_LOCAL) lambda create-function \
		--function-name event \
		--runtime provided.al2023 \
		--handler bootstrap \
		--role arn:aws:iam::000000000000:role/event-lambda-role \
		--zip-file fileb://lambda/event-lambda/function.zip

# ローカル環境のlambdaを更新
update-local-event-lambda:
	$(AWS_LOCAL) lambda update-function-code \
		--function-name event \
		--zip-file fileb://lambda/event-lambda/function.zip

# =====================
# api-lambda用の定義
# =====================
# go.mod更新
go-mod-tidy-api-lambda:
	docker compose run --rm go-lambda go -C ./api-lambda mod tidy

# フォーマット修正
fmt-api-lambda:
	docker compose run --rm go-lambda \
		sh -c 'cd api-lambda && golangci-lint fmt -v ./...'

# lint実行
lint-api-lambda:
	docker compose run --rm go-lambda \
		sh -c 'cd api-lambda && golangci-lint run -v ./...'

# unitテスト実行
test-unit-api-lambda:
	docker compose run --rm go-lambda \
		env ENV=testing \
		go -C ./api-lambda test -v -cover -tags=unit \
			$$(docker compose run --rm go-lambda env ENV=testing go -C ./api-lambda list -f '{{if or .TestGoFiles .XTestGoFiles}}{{.ImportPath}}{{end}}' -tags=unit ./...)

# integrationテスト実行
test-integration-api-lambda:
	docker compose run --rm go-lambda \
		env ENV=testing \
		go -C ./api-lambda test -v -cover -tags=integration \
			$$(docker compose run --rm go-lambda env ENV=testing go -C ./api-lambda list -f '{{if or .TestGoFiles .XTestGoFiles}}{{.ImportPath}}{{end}}' -tags=integration ./...)

# ローカルサーバー起動
start-server-api-lambda:
	LAMBDA_DIR=api-lambda docker compose up -d

# ビルド
build-api-lambda:
	docker compose run --rm \
		-e GOOS=linux \
		-e GOARCH=amd64 \
		-e CGO_ENABLED=0 \
		go-lambda \
		go -C ./api-lambda build -tags lambda.norpc -o bootstrap main.go

	docker compose run --rm go-lambda \
		zip -j api-lambda/function.zip api-lambda/bootstrap

# ローカル環境にデプロイ
deploy-local-api-lambda:
	$(AWS_LOCAL) iam create-role \
		--role-name api-lambda-role \
		--assume-role-policy-document \
			'{}'

	$(AWS_LOCAL) iam create-policy \
		--policy-name api-lambda-policy \
		--policy-document \
			'{"Version":"2012-10-17","Statement":[]}'

	$(AWS_LOCAL) iam attach-role-policy \
		--role-name api-lambda-role \
		--policy-arn arn:aws:iam::000000000000:policy/api-lambda-policy

	$(AWS_LOCAL) lambda create-function \
		--function-name api \
		--runtime provided.al2023 \
		--handler bootstrap \
		--role arn:aws:iam::000000000000:role/api-lambda-role \
		--zip-file fileb://lambda/api-lambda/function.zip

# ローカル環境のlambdaを更新
update-local-api-lambda:
	$(AWS_LOCAL) lambda update-function-code \
		--function-name api \
		--zip-file fileb://lambda/api-lambda/function.zip

# Lambda Function URLの作成
create-local-func-url-api-lambda:
	$(AWS_LOCAL) lambda create-function-url-config \
		--function-name api \
		--auth-type NONE

# Lambda Function URLの削除
delete-local-func-url-api-lambda:
	$(AWS_LOCAL) lambda delete-function-url-config \
		--function-name api

# API Gatewayの作成
create-local-apigateway-api-lambda:
	@set -e; \
	API_ID=$$($(AWS_LOCAL) apigatewayv2 create-api \
		--name api-gateway \
		--protocol-type HTTP \
		--target arn:aws:lambda:ap-northeast-1:000000000000:function:api \
		--query ApiId \
		--output text); \
	echo "API_ID=$$API_ID"; \
	INTEGRATION_ID=$$($(AWS_LOCAL) apigatewayv2 create-integration \
		--api-id "$$API_ID" \
		--integration-type AWS_PROXY \
		--integration-method POST \
		--payload-format-version 2.0 \
		--integration-uri arn:aws:lambda:ap-northeast-1:000000000000:function:api \
		--query IntegrationId \
		--output text); \
	echo "INTEGRATION_ID=$$INTEGRATION_ID"; \
	$(AWS_LOCAL) apigatewayv2 create-route \
		--api-id "$$API_ID" \
		--route-key '$$default' \
		--target "integrations/$$INTEGRATION_ID"; \
	$(AWS_LOCAL) apigatewayv2 create-stage \
		--api-id "$$API_ID" \
		--stage-name '$$default' \
		--auto-deploy; \
	echo "URL=http://localhost:4566/execute-api/$$API_ID/\$$default"
