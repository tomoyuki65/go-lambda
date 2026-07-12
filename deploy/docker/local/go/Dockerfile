FROM golang:1.26.5-alpine3.23

# インストール可能なパッケージ一覧の更新
RUN apk update && \
    apk upgrade && \
    # パッケージのインストール（--no-cacheでキャッシュ削除）
    apk add --no-cache \
            curl \
            zip

WORKDIR /go/src

COPY ./src .

# go.modがあれば依存関係をインストール
RUN for dir in ./*; do \
      if [ -d "$dir" ] && [ -f "$dir/go.mod" ]; then \
        echo "Downloading dependencies in $dir"; \
        (cd "$dir" && go mod download); \
      fi; \
    done

# 開発用のライブラリをインストール
RUN curl -sSfL https://golangci-lint.run/install.sh | sh -s -- -b $(go env GOPATH)/bin v2.12.2
RUN go install go.uber.org/mock/mockgen@v0.6.0

EXPOSE 8080
