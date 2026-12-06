package kongrun

import (
	"fmt"
	"reflect"
	"slices"
	"strings"

	"github.com/alecthomas/kong"
)

// Completion is a command that prints a completion script for a shell, or
// the suggestions for a command line, which the script asks for. A grammar
// takes it as a command:
//
//	Completion kongrun.Completion `cmd:"" help:"Print a shell completion script."`
//
// The suggestions come from the grammar: the commands, their options, and
// the values of an enum tag. A complete tag lists the values of an option
// or argument instead, such as complete:"major,minor,patch", and
// complete:"dirs" asks the shell for directories.
type Completion struct {
	//nolint:lll // A struct tag doesn't break.
	Shell string `arg:"" name:"shell" enum:"bash,zsh,fish,pwsh,nu" placeholder:"SHELL" help:"The shell: bash, zsh, fish, pwsh, or nu."`
	//nolint:lll // A struct tag doesn't break.
	Words []string `arg:"" name:"words" optional:"" passthrough:"" help:"The words of a command line, after --, to print their suggestions instead of the script."`
}

// Help returns the help of the command.
func (*Completion) Help() string {
	return "Prints a completion script for the shell. With the script installed, Tab completes the commands, " +
		"their options, and the values that they take. " +
		`The script asks "completion SHELL -- WORDS" of the program for the suggestions.`
}

// FlagExcluder is a command that leaves out of the suggestions the flags
// that don't go with the flags that a command line holds already.
type FlagExcluder interface {
	// ExcludedFlags names the flags to leave out, by their long names
	// without dashes, after the given flags.
	ExcludedFlags(given []string) []string
}

// directoriesMarker asks the script to complete directories.
const directoriesMarker = ":dirs:"

// Run prints the script for the shell, or the suggestions for the words.
func (c *Completion) Run(app *kong.Kong) error {
	if len(c.Words) == 0 {
		_, err := fmt.Fprintln(app.Stdout, completionScript(c.Shell, app.Model.Name))
		if err != nil {
			return fmt.Errorf("write the completion script: %w", err)
		}

		return nil
	}

	words := c.Words
	if words[0] == "--" {
		words = words[1:]
	}

	for _, suggestion := range suggest(app.Model.Node, words) {
		if _, err := fmt.Fprintln(app.Stdout, suggestion); err != nil {
			return fmt.Errorf("write the suggestions: %w", err)
		}
	}

	return nil
}

// completionState is where the words of a command line lead.
type completionState struct {
	node *kong.Node
	// givenFlags lists the long names of the flags so far.
	givenFlags []string
	// positionals counts the arguments of the command so far.
	positionals int
	// valueOf is the flag whose value comes next, or nil.
	valueOf *kong.Flag
}

// flagsOf lists the flags of a node and of the nodes above it, which kong
// accepts after the command too.
func flagsOf(node *kong.Node) []*kong.Flag {
	var flags []*kong.Flag
	for current := node; current != nil; current = current.Parent {
		flags = append(flags, current.Flags...)
	}

	return flags
}

func findFlag(node *kong.Node, word string) *kong.Flag {
	name, _, _ := strings.Cut(word, "=")

	for _, flag := range flagsOf(node) {
		isLong := name == "--"+flag.Name
		isShort := flag.Short != 0 && name == "-"+string(flag.Short)

		if isLong || isShort {
			return flag
		}
	}

	return nil
}

func findCommand(node *kong.Node, word string) *kong.Node {
	for _, child := range node.Children {
		if child.Type == kong.CommandNode && (child.Name == word || slices.Contains(child.Aliases, word)) {
			return child
		}
	}

	return nil
}

// walkFlag follows a word that is a flag.
func walkFlag(state completionState, word string) completionState {
	flag := findFlag(state.node, word)
	if flag == nil {
		return state
	}

	state.givenFlags = append(state.givenFlags, flag.Name)

	takesValue := !flag.IsBool() && !strings.Contains(word, "=")
	if takesValue {
		state.valueOf = flag
	}

	return state
}

// walk follows the words that the user completed already.
func walk(root *kong.Node, words []string) completionState {
	state := completionState{node: root}

	for _, word := range words {
		if state.valueOf != nil {
			state.valueOf = nil

			continue
		}

		if strings.HasPrefix(word, "-") {
			state = walkFlag(state, word)

			continue
		}

		if child := findCommand(state.node, word); child != nil {
			state = completionState{node: child, givenFlags: state.givenFlags}

			continue
		}

		state.positionals++
	}

	return state
}

// valuesOf lists the values that an option or argument accepts, from its
// complete tag or its enum. A complete tag of "dirs" asks for directories.
func valuesOf(value *kong.Value) []string {
	if value.Tag != nil && value.Tag.Has("complete") {
		return strings.Split(value.Tag.Get("complete"), ",")
	}

	if value.Enum != "" {
		return strings.Split(value.Enum, ",")
	}

	return nil
}

func withPrefix(candidates []string, prefix string) []string {
	var matching []string

	for _, candidate := range candidates {
		if strings.HasPrefix(candidate, prefix) {
			matching = append(matching, candidate)
		}
	}

	return matching
}

// suggestValues suggests the values of an option or argument.
func suggestValues(value *kong.Value, prefix string) []string {
	values := valuesOf(value)
	if slices.Equal(values, []string{"dirs"}) {
		return []string{directoriesMarker + prefix}
	}

	return withPrefix(values, prefix)
}

// excludedFlags asks the command of the state which flags to leave out.
func excludedFlags(state completionState) []string {
	excluder, ok := reflect.TypeAssert[FlagExcluder](state.node.Target.Addr())
	if !ok {
		return nil
	}

	return excluder.ExcludedFlags(state.givenFlags)
}

// suggestFlags suggests the long names of the flags that may come next.
func suggestFlags(state completionState, prefix string) []string {
	excluded := excludedFlags(state)

	var names []string

	for _, flag := range flagsOf(state.node) {
		isRepeatable := flag.IsSlice()
		isGiven := slices.Contains(state.givenFlags, flag.Name) && !isRepeatable
		isLeftOut := flag.Hidden || isGiven || slices.Contains(excluded, flag.Name) || flag.Name == "help"

		if !isLeftOut {
			names = append(names, "--"+flag.Name)
		}
	}

	return withPrefix(names, prefix)
}

// suggestArguments suggests the commands below a node, or the values of
// its next argument.
func suggestArguments(state completionState, prefix string) []string {
	var commands []string

	for _, child := range state.node.Children {
		if child.Type == kong.CommandNode && !child.Hidden {
			commands = append(commands, child.Name)
		}
	}

	if len(commands) > 0 {
		return withPrefix(commands, prefix)
	}

	if state.positionals < len(state.node.Positional) {
		return suggestValues(state.node.Positional[state.positionals], prefix)
	}

	return nil
}

// suggest lists the suggestions for the last word of a command line, which
// the user types, after the words before it.
func suggest(root *kong.Node, words []string) []string {
	if len(words) == 0 {
		words = []string{""}
	}

	prefix := words[len(words)-1]
	state := walk(root, words[:len(words)-1])

	switch {
	case state.valueOf != nil:
		return suggestValues(state.valueOf.Value, prefix)
	case strings.HasPrefix(prefix, "-"):
		return suggestFlags(state, prefix)
	}

	return suggestArguments(state, prefix)
}
