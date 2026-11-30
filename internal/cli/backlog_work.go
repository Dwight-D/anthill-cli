package cli

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/Dwight-D/anthill-cli/internal/backlog"
)

func (a *App) newBacklogStage() *cobra.Command {
	var by string
	var clear bool
	cmd := &cobra.Command{
		Use:   "stage <id> <stage> | <id> --clear",
		Short: "Set or clear the task-loop stage of an item",
		Long: "Stages: " + strings.Join(backlog.StageNames(), ", ") + ".\n" +
			"Succeeds from any status and whoever holds the claim.\n" +
			"Creates the item's work directory. Setting the current value again is a no-op.",
		Args: cobra.RangeArgs(1, 2),
		RunE: func(cmd *cobra.Command, args []string) error {
			stage := ""
			switch {
			case clear && len(args) == 2:
				return usageErr("--clear takes no <stage>")
			case !clear && len(args) == 1:
				return usageErr("provide a <stage> or --clear")
			case !clear:
				stage = args[1]
			}
			store, it, err := a.findItem(args[0])
			if err != nil {
				return err
			}
			changed, err := store.SetStage(it, stage, clear, by)
			if err != nil {
				return wrapStoreErr(err)
			}
			switch {
			case !changed:
				return a.emitTransition(it, "%s stage unchanged", it.ID)
			case clear:
				return a.emitTransition(it, "cleared stage of %s", it.ID)
			}
			return a.emitTransition(it, "stage %s: %s", it.ID, stage)
		},
	}
	cmd.Flags().BoolVar(&clear, "clear", false, "clear the stage")
	cmd.Flags().StringVar(&by, "by", "", "caller handle (default: $ANTHILL_ACTOR, else role:session, else OS user)")
	return cmd
}

func (a *App) newBacklogAttach() *cobra.Command {
	var replace, detach bool
	var by string
	cmd := &cobra.Command{
		Use:   "attach <id> <slot> <path> | <id> <slot> --detach",
		Short: "Point a work-directory slot at an existing document",
		Long: "Attachable slots: instructions, requirements, research, context, spec.\n" +
			"A spec or research attachment is stored in the item's spec / research field; the other slots in a\n" +
			"pointer file <slot>.attach in the work directory.\n" +
			"<path> must be an existing regular file inside the installation root; it is stored root-relative.\n" +
			"An existing <slot>.md is refused unless --replace (moves it to history/).",
		Args: cobra.RangeArgs(2, 3),
		RunE: func(cmd *cobra.Command, args []string) error {
			switch {
			case detach && len(args) != 2:
				return usageErr("--detach takes <id> <slot> only")
			case !detach && len(args) != 3:
				return usageErr("provide <id> <slot> <path>")
			case detach && replace:
				return usageErr("--replace and --detach are mutually exclusive")
			}
			store, it, err := a.findItem(args[0])
			if err != nil {
				return err
			}
			slot := args[1]
			if detach {
				if err := store.Detach(it, slot, by); err != nil {
					return wrapStoreErr(err)
				}
				return a.emitTransition(it, "detached %s from %s", slot, it.ID)
			}
			rel, err := store.Attach(it, slot, args[2], replace, by)
			if err != nil {
				return wrapStoreErr(err)
			}
			return a.emitTransition(it, "attached %s to %s %s", rel, it.ID, slot)
		},
	}
	cmd.Flags().BoolVar(&replace, "replace", false, "move an existing <slot>.md to history/ first")
	cmd.Flags().BoolVar(&detach, "detach", false, "remove the slot's attachment")
	cmd.Flags().StringVar(&by, "by", "", "caller handle (default: $ANTHILL_ACTOR, else role:session, else OS user)")
	return cmd
}

func (a *App) newBacklogWork() *cobra.Command {
	var init, start bool
	var clear []string
	var by string
	var pl backlog.PlacementOptions
	cmd := &cobra.Command{
		Use:   "work <id> [--init] [--clear <slot>]... | <id> --start [--placement current|branch|worktree] --json",
		Short: "Show an item's task-loop work directory and slots (read-only unless --init / --clear)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if start {
				if !a.json {
					return validationErr("--start requires --json")
				}
				if init || len(clear) > 0 {
					return validationErr("--start takes no --init or --clear")
				}
			} else if pl != (backlog.PlacementOptions{}) {
				return validationErr("--placement, --branch, --checkout and --worktree need --start")
			}
			store, it, err := a.findItem(args[0])
			if err != nil {
				return err
			}
			if start {
				sw, err := store.StartWork(it, pl)
				if err != nil {
					return wrapStoreErr(err)
				}
				return a.emitJSON(sw)
			}
			if len(clear) > 0 {
				moved, err := store.ClearSlots(it, clear, by)
				if err != nil {
					return wrapStoreErr(err)
				}
				for _, s := range moved {
					a.note("cleared %s of %s (moved to history/)", s, it.ID)
				}
			}
			if init {
				if err := store.InitWork(it); err != nil {
					return internalErr(err.Error())
				}
			}
			v := store.ResolveWork(it)
			if a.json {
				return a.emitJSON(v)
			}
			for _, slot := range backlog.Slots {
				info := v.Slots[slot]
				line := fmt.Sprintf("%-13s %-8s %s", slot, info.Kind, info.Path)
				if info.Result != "" {
					line += " result=" + info.Result
				}
				a.answer("%s", strings.TrimRight(line, " "))
			}
			stage := v.Stage
			if stage == "" {
				stage = "-"
			}
			a.answer("stage %s", stage)
			for _, p := range v.Problems {
				a.note("problem: %s", p)
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&init, "init", false, "create the work directory (and work/.gitignore)")
	cmd.Flags().StringArrayVar(&clear, "clear", nil, "move a slot to history/ (repeatable)")
	cmd.Flags().StringVar(&by, "by", "", "caller handle for the Log line")
	cmd.Flags().BoolVar(&start, "start", false, "preflight: claim as task-loop:<KEY>, verify placement, read bindings (needs --json)")
	cmd.Flags().StringVar(&pl.Mode, "placement", "", "with --start: current|branch|worktree")
	cmd.Flags().StringVar(&pl.Branch, "branch", "", "with --start: expected branch name")
	cmd.Flags().StringVar(&pl.Checkout, "checkout", "", "with --start: directory git runs in")
	cmd.Flags().StringVar(&pl.Worktree, "worktree", "", "with --start --placement worktree: the linked worktree path")
	return cmd
}

func (a *App) newBacklogPlan() *cobra.Command {
	var research, spec, test, planFile, acceptanceFile, by string
	var clear []string
	var force bool
	cmd := &cobra.Command{
		Use:   "plan <id> [--research none|needed] [--spec brief|full] [--test <mode>[,<mode>...]] [--plan-file <path>] [--acceptance-file <path>] [--clear <field>]...",
		Short: "Record an item's plan: research, spec and test decisions, the ## Plan entry",
		Long: "Plan fields are fill-only: a field that already holds a different value is refused (exit 5)\n" +
			"unless --force. --clear <research|spec|test> empties a field. Paths for research and spec are\n" +
			"written by 'attach'. --plan-file appends its content as one entry to ## Plan;\n" +
			"--acceptance-file writes ## Acceptance only when that section is empty.\n" +
			"Test modes: " + strings.Join(backlog.TestModes, ", ") + ".\n" +
			"Succeeds from any status and whoever holds the claim; the call is atomic.",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			f := cmd.Flags()
			o := backlog.PlanOptions{Research: research, Spec: spec, Clear: clear, Force: force}
			if test != "" {
				modes, err := backlog.ParseTestModes(test)
				if err != nil {
					return wrapStoreErr(err)
				}
				o.Test = modes
			}
			if f.Changed("test") && test == "" {
				return validationErr("--test needs at least one mode (legal: " + strings.Join(backlog.TestModes, ", ") + ")")
			}
			if planFile != "" {
				data, err := os.ReadFile(planFile)
				if err != nil {
					return validationErr("cannot read plan file: " + err.Error())
				}
				o.PlanText, o.PlanTextSet = string(data), true
			}
			if acceptanceFile != "" {
				data, err := os.ReadFile(acceptanceFile)
				if err != nil {
					return validationErr("cannot read acceptance file: " + err.Error())
				}
				o.Acceptance, o.AcceptanceSet = string(data), true
			}
			if research == "" && spec == "" && test == "" && planFile == "" && acceptanceFile == "" && len(clear) == 0 {
				return validationErr("provide at least one of --research, --spec, --test, --plan-file, --acceptance-file, --clear")
			}
			store, it, err := a.findItem(args[0])
			if err != nil {
				return err
			}
			changed, err := store.Plan(it, o, by)
			if err != nil {
				return wrapStoreErr(err)
			}
			if !changed {
				return a.emitTransition(it, "%s plan unchanged", it.ID)
			}
			return a.emitTransition(it, "planned %s", it.ID)
		},
	}
	cmd.Flags().StringVar(&research, "research", "", "none|needed")
	cmd.Flags().StringVar(&spec, "spec", "", "brief|full")
	cmd.Flags().StringVar(&test, "test", "", "comma-separated test modes")
	cmd.Flags().StringVar(&planFile, "plan-file", "", "append this file's content as an entry to ## Plan")
	cmd.Flags().StringVar(&acceptanceFile, "acceptance-file", "", "write ## Acceptance from this file (only when empty)")
	cmd.Flags().StringArrayVar(&clear, "clear", nil, "empty a plan field: research|spec|test (repeatable)")
	cmd.Flags().BoolVar(&force, "force", false, "overwrite a decided field")
	cmd.Flags().StringVar(&by, "by", "", "caller handle (default: $ANTHILL_ACTOR, else role:session, else OS user)")
	return cmd
}
