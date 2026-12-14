function tp() {
    local dir
    case "${1-}" in
        init|install|-d|--delete|-dC|--dC|-a|--add|-l|--list|-p|--print|-n|--names|-c|--check|-h|--help)
            goto "$@"
            ;;
        *)
            dir=$(goto "$@") || return $?
            if [ -z "$dir" ] || [ ! -d "$dir" ]; then
                printf 'goto: destination is not a directory: %s\n' "$dir" >&2
                return 1
            fi
            builtin cd -- "$dir"
            ;;
    esac
}
