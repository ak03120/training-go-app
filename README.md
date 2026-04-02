# Example App

新卒エンジニア研修 2025で作成したサンプルアプリです。

簡単な応答を返すWebサーバーとDB、その他メトリクスを返すWebサーバーを含んでいます。

IaCに関する説明は、IaCのリポジトリをご覧ください。

IaCのリポジトリ：https://github.com/ak03120/training-go-app/tree/main/go-iac

## 開発環境構築手順

1. 社内GitLabよりソースコードをクローンします。

   ```shell
   git clone https://github.com/ak03120/go-app.git
   ```

1. Dev Containerでプロジェクトを開きます。
   - VSCodeの画面左下のアイコンから、「コンテナーで再度開く」を選択。
   - コンテナ上で開くことができたら開発を始めることができます。

1. コンテナイメージをビルド、実行して動作を確認します。

   ```shell
   docker compose build
   docker compose up
   ```

## 実行手順

### コンテナをプルして実行する場合

```shell
docker pull registry.gitlab.com/ak03120/go-app:latest
docker compose up
```

### ローカルでコンテナイメージをビルドして実行する場合

```shell
docker compose build
docker compose up
```

## アプリのオプションを変更する

### Dockerを使って起動する場合

1. docker-compose.ymlのappセクションを編集する

   ```yml
   entrypoint:
     - ./goapp
     # 変更不可
     - --port=8080
     # サーバーを起動するポート番号
     # 例： --port=80 --port=18080
     - --ip=0.0.0.0
     # サーバーを起動するIPアドレス
     # 例： --ip=192.168.0.100 --ip=127.0.0.1
     - --loglevel=info
   # 出力するログレベル
   # 例： --loglevel=debug --loglevel=warn --loglevel=error --loglevel=off
   ```

## 依存サービスについて

このアプリでは、DBを使用します。
必要な依存サービスが動作するコンテナはdocker-compose.ymlに含まれていますが、手動で構築する場合は以下に従ってください。

### DBサービスのみ起動する方法

```shell
docker compose up db
```

もしくは

```shell
docker run -e POSTGRES_USER=db_user -e POSTGRES_PASSWORD=db_password -e POSTGRES_DB=my_db -v volume-db:/var/lib/postgresql/data -p 5432:5432 postgres:13
```

## エンジニア研修を終えての感想

リポジトリとしての観点から見ると、コミットメッセージやGitLabの使い方、READMEなどはできていたように感じる。

アプリとしての観点から見ると、アプリ自体に機能を実装するところまではできなかったし、DBも接続しているだけなのでもう少し時間があればその辺りを充実させたかった。

実際に仕事をしていると、0からリポジトリを作ることは少ないのでとてもいい経験になった。

チームを思いやれるようなリポジトリを今後も構築していきたいと思った。

研修の準備に関わってくださった皆様においては、日々業務でお忙しいところ私たちのために研修をしていただき本当にありがとうございます。

---

<!--
* 必要最低限のドキュメントの整備
    * `README.md`
        1. このアプリがなにか
            * これが抜け落ちてる人多いです
            * これがないと、他人が見るとそもそもこれは何？となります
        1. プロジェクト全体の説明
            * プロジェクトの一部であれば、プロジェクトの全体がわかる説明を軽く書く
        1. 開発環境構築方法
            * Dev Containerで開く旨をここに記載する
        1. 依存サービスの説明（DBやキャッシュ等）
            * どういうデータベースを使うか、など
            * 特定のバージョンや設定が必要な場合はその情報なども記載します
        1. ローカルでのビルド方法、動作方法
            * ローカルで動かす = 本番同等のビルド物をローカルで動かす
        1. ローカルでの開発方法
            * 上記動作方法とは異なる、開発のみの動作方法があれば記載する
        1. 本番環境へのデプロイの方法 (≒インストール方法)
            * 本番想定のビルド物の作成
            * 直接デプロイするのではなく、一旦コンテナレジストリ等にアップロードし、別リポジトリ(プロジェクト)でデプロイするなど
        1. 環境変数/設定値の説明
            * コマンドライン引数、環境変数、設定ファイルなどでどう設定できるか
            * helpコマンド対応しているなら、その出力をそのまま貼っておくのもあり
        1. 技術制約や設定値での制約を書く
            * 技術制約や既知の課題があれば書く
            * 特定の設定で特定の値を入れた場合に制約が発生しうるならそれも書く
        1. テスト実行方法
            * 単体テスト、結合テスト、E2Eテスト等
            * Redmineのチケットに記載していても、ここから到達不可能なら駄目
    * `CONTRIBUTING.md`
        * このリポジトリにコントリビューション(IssueやMR)する方法を記載
            * まずIssue作ってね、など規定のプロセスがあれば書く
        * 社内リポジトリだと用意してあることは稀だが、あると便利
    * `LICENSE.md`など
        * 社内リポジトリだと不要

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
