# fpn completions for fish: fpn completion fish > ~/.config/fish/completions/fpn.fish

# Asks the fpn binary for completions and turns its `value:description`
# lines into fish's tab-separated form.
function __fpn_complete
    set -l args (commandline -opc)[2..-1]
    set -l current (commandline -ct)
    if string match -q -- '-*' $current
        set -a args $current
    end
    set -l out (command fpn $args --generate-shell-completion 2>/dev/null)
    # Commands that take files print nothing, so offer paths instead.
    if test (count $out) -eq 0; and not string match -q -- '-*' $current
        __fish_complete_path $current
        return
    end
    string replace -r -- '^([^:]+):' '$1'\t $out
end

complete -c fpn -e
complete -c fpn -f -a '(__fpn_complete)'
