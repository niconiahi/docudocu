package command

import "fmt"

func Help() {
	fmt.Println("docudocu - Local documentation search")
	fmt.Println()
	fmt.Println("Commands:")
	fmt.Println("  activate <key>              Activate a license")
	fmt.Println("  license                     Show license status")
	fmt.Println("  sync <package.json>         Sync docs from package.json")
	fmt.Println("  update <target@version>     Download documentation")
	fmt.Println("  index <target@version>      Build search index")
	fmt.Println("  query <target@version> <q>  Search documentation")
	fmt.Println("  status <target@version>     Show documentation status")
	fmt.Println("  serve                       Start MCP server for Claude Code")
	fmt.Println("  help                        Show this help")
	fmt.Println()
	fmt.Println("Examples:")
	fmt.Println("  docudocu sync /some/path/package.json")
	fmt.Println("  docudocu update svelte@5.48.5")
	fmt.Println("  docudocu index svelte@5.48.5")
	fmt.Println("  docudocu query svelte@5.48.5 \"how to use \\$state\"")
	fmt.Println("  docudocu status svelte@5.48.5")
	fmt.Println()
	fmt.Println("Targets:")
	fmt.Println("  svelte       Svelte framework")
	fmt.Println("  svelte-kit   SvelteKit framework")
}
