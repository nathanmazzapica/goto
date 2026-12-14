if [[ -o interactive ]]; then
    if (( ! $+functions[compdef] )); then
        autoload -Uz compinit
        compinit -i
    fi
#compdef tp

_tp() {
	local -a _tp_markers
	_tp_markers=(${(f)"$(goto --names 2>/dev/null)"})
	zstyle ':completion:*:tp:*' sort false
	zstyle ':completion:*:goto:*' sort false

	_arguments -C \
		'(-a --add)'{-a,--add}'[Add marker]' \
		'(-d --delete)'{-d,--delete}'[Delete marker]:marker name:->markers' \
		'-dC[Delete marker without confirmation]:marker name:->markers' \
		'(-l --list)'{-l,--list}'[List markers]' \
		'(-r --recall)'{-r,--recall}'[Return to previous directory]' \
		'(-p --print)'{-p,--print}'[Print marker destination]:marker name:->markers' \
		'(-n --names)'{-n,--names}'[List marker names]' \
		'(-c --check)'{-c,--check}'[Print marker names for the current directory]' \
		'*:marker name:->markers' && return 0

	case $state in
		(markers|default)
			local expl matches
			matches=(${(M)_tp_markers:#${PREFIX}*})
			(( $#matches )) || return 1
			_wanted markers expl 'marker' compadd -Q -U -a matches
		;;
	esac
}


    if (( $+functions[compdef] )); then
        compdef _tp tp
    fi
fi
