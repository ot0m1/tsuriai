# tsuriai

1 回の操作で複数のストア（DB・別の DB・ファイル）を書き換えるシステムで、ストアどうしの食い違いを全件で洗い出す CLI です。

例えば「アカウント作成」が、アプリの DB に行を足し、メールサーバーの DB に行を足し、ディスクにディレクトリを作るとします。この 3 つは 1 つのトランザクションにまとまらないので、途中で失敗するとストアごとに結果が分かれ、そのまま残ります。tsuriai は、その食い違いを問い合わせが来る前に一覧で出します。

- どちらのストアが正しいかは判定しません。食い違いを出すところまでで、直すのは人です
- 形の違うデータ源を、キーを正規化しながら突き合わせます（大文字小文字・前後の空白・パスからアドレスへの変換など）
- 取得の間に作成・削除されたものを誤検知にしないよう、食い違ったキーだけを時間を置いて取り直し、2 回とも食い違ったものだけを出します

## 試す

Docker があれば、わざと不整合を仕込んだ環境で動きを確認できます。

```sh
git clone https://github.com/ot0m1/tsuriai
cd tsuriai/examples/mail
docker compose run --rm --build tsuriai
docker compose down
```

MySQL（アプリの DB）・PostgreSQL（メールサーバーの DB）・ディレクトリ（maildir）の 3 つを突き合わせ、次のように出力します。

```
every-account-has-a-mailbox (equal app mailserver): 2
  only in app: carol@example.com
  only in mailserver: erin@example.com
every-mailbox-has-a-maildir (equal mailserver maildir): 2
  only in mailserver: erin@example.com
  only in maildir: frank@example.com
plan-matches (field app mailserver): 1
  mismatch: bob@example.com (app="free" mailserver="pro")
```

アプリの DB にある `Dave@Example.com` は、キーを小文字にそろえるので、メールサーバーの `dave@example.com` と一致します。

## インストール

```sh
go install github.com/ot0m1/tsuriai/cmd/tsuriai@latest
```

## 使い方

```sh
tsuriai -c tsuriai.yaml               # テキストで出力
tsuriai -c tsuriai.yaml -format json  # JSON で出力
```

終了コードは、食い違いなしで 0、ありで 1、設定や接続のエラーで 2 です。cron や CI からそのまま使えます。

## 設定

```yaml
sources:
  - name: app
    driver: mysql            # mysql / postgres / command
    dsn_env: APP_DSN         # DSN は環境変数で渡す
    query: SELECT email, plan FROM accounts WHERE deleted = 0
    key:
      columns: [email]       # 複数指定するとタブでつないだものがキーになる
      transform:
        - trim: true
        - lower: true

  - name: maildir
    driver: command          # シェルを通さずに実行する。1 行 1 レコード、タブ区切り
    command: [find, /data/mail, -mindepth, "2", -maxdepth, "2", -type, d]
    columns: [path]
    key:
      columns: [path]
      transform:
        - regex: ^/data/mail/([^/]+)/([^/]+)$
          replace: $2@$1

rules:
  - name: every-account-has-a-maildir
    type: equal              # subset / equal / field
    a: app
    b: maildir

recheck: 30s                 # 0 または省略で取り直さない
```

| type | 意味 | 出すもの |
|---|---|---|
| `subset` | a のキーはすべて b にもある | a にだけあるキー |
| `equal` | a と b のキーが一致する | 片方にだけあるキー（両方向） |
| `field` | 両方にあるキーで、`field_a` と `field_b` の値が一致する | 値が食い違うキー |

1 つのソースの中でキーが重複したときは、標準エラーに件数を出し、後の行を使います。

## 本番で使うとき

- 取得は全件を読みます。DB はレプリカやバックアップから復元したものを読むようにしてください
- 出力にはキー（メールアドレスなど）がそのまま載ります。出力の置き場所に注意してください

## ライセンス

MIT
