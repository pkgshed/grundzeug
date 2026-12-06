package kongrun

import "strings"

// programPlaceholder stands for the name of the program in the completion
// scripts.
const programPlaceholder = "PROGRAM"

// completionScript returns the script that registers the completion of the
// program in the shell. The script asks the program for the suggestions of
// the command line.
func completionScript(shell, program string) string {
	return strings.ReplaceAll(completionScripts[shell], programPlaceholder, program)
}

// completionScripts are the scripts of the shells, with programPlaceholder
// for the name of the program.
var completionScripts = map[string]string{
	"bash": `# The completion of PROGRAM for bash, which "PROGRAM completion bash" prints.
_PROGRAM() {
    local IFS=$'\n'
    local suggestions
    suggestions=($(PROGRAM completion bash -- "${COMP_WORDS[@]:1:COMP_CWORD}" 2>/dev/null))
    if [[ ${suggestions[0]} == :dirs:* ]]; then
        COMPREPLY=($(compgen -d -- "${COMP_WORDS[COMP_CWORD]}"))
    else
        COMPREPLY=("${suggestions[@]}")
    fi
}
complete -o filenames -F _PROGRAM -- PROGRAM`,

	"zsh": `#compdef PROGRAM
# The completion of PROGRAM for zsh, which "PROGRAM completion zsh" prints.
_PROGRAM() {
    local -a suggestions
    suggestions=("${(@f)$(PROGRAM completion zsh -- "${(@)words[2,CURRENT]}" 2>/dev/null)}")
    if [[ ${suggestions[1]} == :dirs:* ]]; then
        _files -/
    elif (( ${#suggestions} > 0 )) && [[ -n ${suggestions[1]} ]]; then
        compadd -- "${suggestions[@]}"
    fi
}
if [[ ${funcstack[1]} == _PROGRAM ]]; then
    _PROGRAM "$@"
else
    compdef _PROGRAM PROGRAM
fi`,

	"fish": `# The completion of PROGRAM for fish, which "PROGRAM completion fish" prints.
function __PROGRAM_complete
    set -l words (commandline -opc)[2..-1] (commandline -ct)
    set -l suggestions (PROGRAM completion fish -- $words 2>/dev/null)
    if string match -q -- ':dirs:*' $suggestions[1]
        __fish_complete_directories (commandline -ct)
    else
        printf '%s\n' $suggestions
    end
end
complete -c PROGRAM -f -a '(__PROGRAM_complete)'`,

	"pwsh": `# The completion of PROGRAM for PowerShell, which "PROGRAM completion pwsh" prints.
Register-ArgumentCompleter -Native -CommandName PROGRAM -ScriptBlock {
    param($wordToComplete, $commandAst, $cursorPosition)
    $words = @($commandAst.CommandElements |
        Where-Object { $_.Extent.EndOffset -le $cursorPosition } |
        Select-Object -Skip 1 |
        ForEach-Object { $_.ToString() })
    if ($wordToComplete -eq '') { $words += '' }
    $suggestions = @(PROGRAM completion pwsh -- @words 2>$null)
    if ($suggestions.Count -gt 0 -and $suggestions[0].StartsWith(':dirs:')) {
        Get-ChildItem -Directory -Path "$wordToComplete*" | ForEach-Object {
            [System.Management.Automation.CompletionResult]::new($_.Name, $_.Name, 'ProviderContainer', $_.Name)
        }
        return
    }
    $suggestions | ForEach-Object {
        [System.Management.Automation.CompletionResult]::new($_, $_, 'ParameterValue', $_)
    }
}`,

	"nu": `# The completion of PROGRAM for Nushell, which "PROGRAM completion nu" prints.
def "nu-complete PROGRAM" [context: string] {
    let words = ($context | split row -r '\s+' | skip 1)
    let suggestions = (^PROGRAM completion nu -- ...$words | lines)
    if (($suggestions | length) > 0) and ($suggestions | first | str starts-with ':dirs:') {
        let prefix = ($words | last)
        return (ls -a | where type == dir | get name | where {|name| $name starts-with $prefix })
    }
    $suggestions
}

export extern "PROGRAM" [...words: string@"nu-complete PROGRAM"]`,
}
