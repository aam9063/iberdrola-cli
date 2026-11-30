package cli

import (
	"github.com/spf13/cobra"
)

// newRootCommand builds the whole command tree. Cobra owns the wiring and
// the parsing; the streams stay under internal/output's contract (AGENTS.md
// 5.1): cobra's own writer is redirected through the runtime, so help and
// usage text reach stdout only via output.Plain.
func newRootCommand(rt *runContext) *cobra.Command {
	root := &cobra.Command{
		Use:   "iberdrola",
		Short: "Lee los datos de tu suministro eléctrico (Datadis, i-DE, Iberdrola Clientes)",
		Long: `iberdrola — Lee los datos de tu suministro eléctrico (Datadis, i-DE, Iberdrola Clientes).

Proyecto independiente, no afiliado a Iberdrola, i-DE ni Datadis.
Sin argumentos y en una terminal abrirá la TUI interactiva; por ahora muestra esta ayuda.`,
		// The bare binary shows the help and exits 2 until the TUI exists
		// (docs/ARRANQUE.md §5.4, T-S1: without a TTY it never draws).
		RunE: func(cmd *cobra.Command, args []string) error {
			return helpAndUsageError(cmd)
		},
		SilenceErrors: true, // errors render through the §6.3 envelope
		SilenceUsage:  true,
	}
	root.SetOut(cobraWriter{rt.writeStdout})
	root.SetErr(cobraWriter{rt.writeStderr})
	root.PersistentFlags().Bool("no-color", false, "desactiva el color en la salida legible (igual que NO_COLOR)")
	root.PersistentPreRun = func(cmd *cobra.Command, args []string) {
		if wanted, _ := cmd.Flags().GetBool("no-color"); wanted {
			rt.palette.DisableColor()
		}
	}

	root.AddCommand(newAuthCommand(rt))
	applySpanishTemplates(root)
	return root
}

// cobraWriter routes cobra's writes (help, usage, completions) through the
// runtime, which sends every byte through internal/output.
type cobraWriter struct {
	write func(string)
}

func (w cobraWriter) Write(p []byte) (int, error) {
	w.write(string(p))
	return len(p), nil
}

// applySpanishTemplates walks the tree and sets the Spanish help/usage
// templates: the command names and flags stay English, the labels the user
// reads are Spanish (AGENTS.md §6.4).
func applySpanishTemplates(cmd *cobra.Command) {
	cmd.SetUsageTemplate(usageTemplateES)
	cmd.SetHelpTemplate(helpTemplateES)
	for _, sub := range cmd.Commands() {
		applySpanishTemplates(sub)
	}
}

const usageTemplateES = `Uso:{{if .Runnable}}
  {{.UseLine}}{{end}}{{if .HasAvailableSubCommands}}
  {{.CommandPath}} [comando]{{end}}{{if gt (len .Aliases) 0}}

Alias:
  {{.NameAndAliases}}{{end}}{{if .HasAvailableSubCommands}}

Comandos disponibles:{{range .Commands}}{{if (or .IsAvailableCommand (eq .Name "help"))}}
  {{rpad .Name .NamePadding }} {{.Short}}{{end}}{{end}}{{end}}{{if .HasAvailableLocalFlags}}

Flags:
{{.LocalFlags.FlagUsages | trimTrailingWhitespaces}}{{end}}{{if .HasAvailableInheritedFlags}}

Flags heredados:
{{.InheritedFlags.FlagUsages | trimTrailingWhitespaces}}{{end}}{{if .HasAvailableSubCommands}}

Ejecuta «{{.CommandPath}} [comando] --help» para más ayuda sobre un comando.{{end}}`

const helpTemplateES = `{{with (or .Long .Short)}}{{. | trimTrailingWhitespaces}}

{{end}}{{if or .Runnable .HasSubCommands}}{{.UsageString}}{{end}}`
