{{- /*
Copyright (c) 2021-present Fabien Potencier <fabien@symfony.com>

This file is part of Symfony CLI project

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU Affero General Public License as
published by the Free Software Foundation, either version 3 of the
License, or (at your option) any later version.

This program is distributed in the hope that it will be useful,
but WITHOUT ANY WARRANTY; without even the implied warranty of
MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
GNU Affero General Public License for more details.

You should have received a copy of the GNU Affero General Public License
along with this program. If not, see <http://www.gnu.org/licenses/>.
*/ -}}

{{- /*
Bash completions for github.com/symfony-cli/console based projects

References:
  - https://github.com/posener/complete/blob/master/install/bash.go
*/ -}}

# Bash completions for {{ .App.HelpName }}

_{{ .App.HelpName }}_complete() {
    local line=${COMP_LINE:0:COMP_POINT}
    local word=${line##*[[:space:]]} prefix= candidate

    # Bash replaces only the part after the last word-breaking colon.
    if [[ $COMP_WORDBREAKS == *:* && $word == *:* ]]; then
        prefix=${word%:*}:
    fi

    COMPREPLY=()
    while IFS= read -r candidate; do
        COMPREPLY+=("${candidate#"$prefix"}")
    done < <(COMP_LINE="$COMP_LINE" COMP_POINT="$COMP_POINT" "{{ .CurrentBinaryPath }}" self:autocomplete "$@")
}

complete -F _{{ .App.HelpName }}_complete {{ .App.HelpName }}
