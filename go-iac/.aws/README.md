# プロファイルをセットする

## 読み書き (デプロイするならこっち)

```
export AWS_PROFILE=ittraining-readwrite
```

## 読みのみ

```
export AWS_PROFILE=ittraining-readonly
```

## 　クレデンシャルを取得する

```
aws sso login
```

## 発行されたクレデンシャルを確認する

```
aws sts get-caller-identity
```
