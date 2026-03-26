Slack API доступен через CLI `sf` в OrbStack VM.

Выполняй команды через: `orb -m slack-fuse -u root sf <command>`

Команды:
  sf channel <name|ID>              — информация о канале
  sf messages <channel> [limit]     — сообщения канала (по умолчанию 5)
  sf thread <channel> <ts> [limit]  — тред по timestamp сообщения
  sf user <ID>                      — информация о пользователе
  sf search <query> [count]         — поиск сообщений
  sf files [--channel X] [--user X] — файлы

Примеры:
  orb -m slack-fuse -u root sf channel help_mp3
  orb -m slack-fuse -u root sf messages help_mp3 1
  orb -m slack-fuse -u root sf user U097YMLKY
  orb -m slack-fuse -u root sf search "деплой"

НЕ используй Slack MCP инструменты.
