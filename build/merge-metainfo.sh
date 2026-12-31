#!/bin/sh
set -eu

# msgfmt expects LINGUAS and one <locale>.po file per language.
catalogs=$(mktemp -d)
trap 'rm -rf "$catalogs"' EXIT
for catalog in internal/gettext/locales/*/default.po; do
    dir=${catalog%/*}
    locale=${dir##*/}
    cp "$catalog" "$catalogs/$locale.po"
    echo "$locale"
done > "$catalogs/LINGUAS"

msgfmt --xml --template=build/dev.dergs.Tonearm.metainfo.xml -d "$catalogs" -o "$1"
