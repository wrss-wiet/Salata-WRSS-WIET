#!/bin/sh
# Kopiuje zbudowany index.html (szablon Go z meta tagami) do wspólnego wolumenu /shared.
# Backend czyta go stamtąd i wstawia tytuł i opis sałaty, które widać np. w podglądzie linku na Discordzie.
set -e
if [ -d /shared ]; then
  cp /usr/share/nginx/html/index.html /shared/index.html
  echo "40-share-index: index.html skopiowany do /shared"
fi
