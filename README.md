# clean-architecture-with-go

このプロジェクトは Go 言語によるクリーンアーキテクチャの実装例です。

## 必要なツール

以下のツールがインストールされていることを確認してください。

- **Go**: 1.25.5 以上
- **Task**: タスクランナー ([タスクのインストール方法](https://taskfile.dev/installation/))
  - macOS の場合: `brew install go-task` または `go install github.com/go-task/task/v3/cmd/task@latest`
- **SQLite3**: 動作確認用 (`sqlite3` コマンドが利用可能であること)
- **Cコンパイラ**: (macOS の場合は Command Line Tools など) SQLiteドライバ(`go-sqlite3`)のビルドに必要となります。

## セットアップと実行方法

1. **パッケージのダウンロードとビルド**
   
   プロジェクトのルートディレクトリで以下のコマンドを実行します。依存パッケージのダウンロードと、実行ファイルのビルドが行われます。
   ```sh
   task build
   ```

2. **サーバーの起動**
   
   ビルド完了後、以下のコマンドで Web サーバーが `localhost:8080` で起動します。
   ```sh
   task run
   ```
   > 💡 **NOTE**: 初回起動時に `app.db` (SQLite) がまだ存在しない場合は自動で作成され、簡易マイグレーション用SQL (`db/migrations/000001_create_users_table.up.sql`) が自動的に実行され、必要なテーブルが作成されます。

3. **DBの内容確認**
   
   サーバーとは別のターミナルを開き、以下のコマンドを実行することで、SQLite データベース (`app.db`) に保存されている `users` テーブルのレコード一覧を確認できます。
   ```sh
   task check
   ```