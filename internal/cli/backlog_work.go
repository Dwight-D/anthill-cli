package cli

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/Dwight-D/anthill-cli/internal/backlog"
)

func (a *App) newBacklogStage() *cobra.Command {
	var by string
	var clear, force bool
	cmd := &cobra.Command{
		Use:   "stage <id> <stage> | <id> --clear",
		Short: "Set or clear the task-loop stage of an in-progress item (claimant only)",
		Long: "Stages: " + strings.Join(backlog.StageNames(), ", ") + ".\n" +
			"The item must be in-progress and the caller must be its claimant unless --force.\n" +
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
			changed, err := store.SetStage(it, stage, clear, by, force)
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
	cmd.Flags().BoolVar(&force, "force", false, "set the stage on behalf of another claimant")
	return cmd
}

func (a *App) newBacklogAttach() *cobra.Command {
	var replace, detach bool
	var by string
	cmd := &cobra.Command{
		Use:   "attach <id> <slot> <path> | <id> <slot> --detach",
		Short: "Point a work-directory slot at an existing document",
		Long: "Attachable slots: instructions, requirements, research, context, spec.\n" +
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
	var init bool
	var clear []string
	var by string
	cmd := &cobra.Command{
		Use:   "work <id> [--init] [--clear <slot>]...",
		Short: "Show an item's task-loop work directory and slots (read-only unless --init / --clear)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			store, it, err := a.findItem(args[0])
			if err != nil {
				return err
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
	return cmd
}
