# Example App for IaC

新卒エンジニア研修2025で作成したサンプルアプリのIaC用リポジトリです。

サンプルアプリをKubernetes環境へデプロイするためのファイル群です。

アプリ本体に関する説明は、アプリ本体のリポジトリをご覧ください。

アプリ本体のリポジトリ：https://github.com/ak03120/go-app

## 開発環境構築手順

1. 社内GitLabよりソースコードをクローンします。

   ```shell
   git clone https://github.com/ak03120/go-iac.git
   ```

1. Dev Containerでプロジェクトを開きます。
   - VSCodeの画面左下のアイコンから、「コンテナーで再度開く」を選択。
   - コンテナ上で開くことができたら開発を始めることができます。

1. クレデンシャルを取得する

   ```shell
   aws sso login
   ```

1. 発行されたクレデンシャルを確認する

   ```shell
   aws sts get-caller-identity
   ```

1. Kubeconfigを取得する

   ```shell
   aws eks update-kubeconfig --name ak03120-dev
   ```

1. コンテキストを書き換えて、Namespaceをデフォルトに設定する

   ```shell
   # エンジニア研修用
   kubectl config set-context $(kubectl config current-context) --namespace=ittraining

   # ポテンシャル研修STEP2用
   kubectl config set-context $(kubectl config current-context) --namespace=ittraining
   ```

1. Kubernetesへアクセスできることを確認する

   ```shell
   kubectl get pods
   # エラーが起きなければ問題ない
   # No resources found in ittraining namespace. はリソースがないというだけで、エラーではない.
   ```

## Kubernetesへのデプロイ手順

上記の「開発環境構築」が完了している前提での説明です。

1. Kubernetesにアプリをデプロイする

   ```shell
   kubectl apply -f apply.yml
   ```

1. 開発が終了したらデプロイしたリソースを削除する

   ```shell
   kubectl delete -f apply.yml
   ```

## 認証情報の更新

上記の「開発環境構築」が完了している前提での説明です。

1. 認証情報を作成する

   ```shell
   kubectl create secret docker-registry cred-ak03120-temp \
   --docker-server=registry.gitlab.com \
   --docker-username=ak03120 \
   --docker-password=<GitLabのトークン> \
   --docker-email=<GitLabのメール>
   ```

1. 保存された認証情報を表示する

   ```shell
   kubectl get secret cred-ak03120-temp -o yaml
   ```

1. 表示された認証情報を編集する

   ```yml
   apiVersion: v1
   data:
     .dockerconfigjson: ...
   kind: Secret
   metadata:
     creationTimestamp: "XXXX-XX-XXTXX:XX:XXZ"
     name: cred-ak03120
     namespace: ittraining
     resourceVersion: "..."
     uid: ...
   type: kubernetes.io/dockerconfigjson
   ```

   - `name: cred-ak03120-temp`の`-temp`は名前被り対策のためなので、消す
   - `creationTimestamp`、`resourceVersion`、`uid`は要らないので消す。

1. apply.ymlに認証情報を書く

   ```yml
   apiVersion: v1
   data:
     .dockerconfigjson: ...
   kind: Secret
   metadata:
     name: cred-ak03120
     namespace: ittraining
   type: kubernetes.io/dockerconfigjson
   ---
   ...
   ```

   最終的にこの内容をapply.ymlに書く。

---

<!--

# Introduction

This is a template for doing go-micro development using GitLab. It's based on the
[helloworld](https://github.com/micro/services/blob/master/helloworld) Go Micro
template.

# Reference links

- [GitLab CI Documentation](https://docs.gitlab.com/ee/ci/)
- [Go Micro Introduction](https://micro.dev/introduction)
- [Go Micro Documentation](https://micro.dev/docs)

# Getting started

First thing to do is update `main.go` with your new project path:

```diff
-       proto "gitlab.com/gitlab-org/project-templates/go-micro/proto"
+       proto "gitlab.com/$YOUR_NAMESPACE/$PROJECT_NAME/proto"
```

Note that these are not actual environment variables, but values you should
replace.

## What's contained in this project

- main.go - is the main definition of the service, handler and client
- proto - contains the protobuf definition of the API

## Dependencies

Install the following

- [micro](https://github.com/micro/micro)
- [protoc-gen-micro](https://github.com/micro/micro/tree/master/cmd/protoc-gen-micro)

## Run Service

```shell
go run main.go --server_address localhost:8080
```

## Query Service

```
micro call --address localhost:8080 greeter Greeter.Hello '{"name": "John"}'
```

## Generate code from protobuf file

Make sure you have installed `protoc` and `protoc-gen-go` as described in https://github.com/go-micro/generator.
You can then generate the go code by running:

```shell
 protoc --go_opt=paths=source_relative --micro_opt=paths=source_relative --proto_path=./proto/ --micro_out=./proto/ --go_out=./proto/ ./proto/greeter.proto
```

-->
