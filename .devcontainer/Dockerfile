FROM mcr.microsoft.com/devcontainers/go:1.23

# 追加ツール（必要に応じて）
RUN apt-get update && apt-get install -y --no-install-recommends \
    curl \
    git \
    && rm -rf /var/lib/apt/lists/*

# 作業ディレクトリ
WORKDIR /workspace

# コンテナ内でGoモジュールを利用する場合
ENV GOPATH=/go
ENV PATH=$GOPATH/bin:/usr/local/go/bin:$PATH
