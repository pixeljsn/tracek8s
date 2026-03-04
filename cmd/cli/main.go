package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"github.com/example/tracek8s/api/v1alpha1"
	"github.com/example/tracek8s/internal/controller"
	"github.com/example/tracek8s/internal/executor"
	"github.com/example/tracek8s/internal/planner"
	"github.com/example/tracek8s/internal/report"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}

	switch os.Args[1] {
	case "plan":
		if err := runPlan(os.Args[2:]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	case "run":
		if err := runExecute(os.Args[2:]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	case "report":
		if err := runReport(os.Args[2:]); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		usage()
		os.Exit(2)
	}
}

func usage() {
	fmt.Println("chaos-cli <plan|run|report> [flags]")
}

func buildExperiment(name string, dryRun bool, pct int, mode string, schedule string) v1alpha1.ChaosExperiment {
	exp := v1alpha1.ChaosExperiment{
		ObjectMeta: v1alpha1.ObjectMeta{Name: name},
		Spec: v1alpha1.ChaosExperimentSpec{
			DryRun: dryRun,
			Faults: []v1alpha1.FaultSpec{{Type: v1alpha1.FaultPodKill, Mode: v1alpha1.FaultModeOne}},
			Safety: v1alpha1.SafetySpec{MaxAffectedPercent: int32(pct)},
		},
	}
	if mode != "" {
		exp.Spec.Schedule.Mode = v1alpha1.ScheduleMode(mode)
		exp.Spec.Schedule.Cron = schedule
	}
	return exp
}

func runPlan(args []string) error {
	fs := flag.NewFlagSet("plan", flag.ContinueOnError)
	name := fs.String("name", "chaos-plan", "experiment name")
	targets := fs.Int("targets", 1, "total targets")
	dryRun := fs.Bool("dry-run", true, "simulate only")
	pct := fs.Int("max-affected-percent", 100, "blast radius percentage")
	if err := fs.Parse(args); err != nil {
		return err
	}

	exp := buildExperiment(*name, *dryRun, *pct, "", "")
	if err := exp.Validate(); err != nil {
		return err
	}
	p, err := planner.Build(exp, *targets)
	if err != nil {
		return err
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(p)
}

func runExecute(args []string) error {
	fs := flag.NewFlagSet("run", flag.ContinueOnError)
	name := fs.String("name", "chaos-run", "experiment name")
	namespace := fs.String("namespace", "default", "namespace")
	targets := fs.Int("targets", 1, "total targets")
	pct := fs.Int("max-affected-percent", 100, "blast radius percentage")
	if err := fs.Parse(args); err != nil {
		return err
	}

	exp := buildExperiment(*name, false, *pct, "", "")
	registry := executor.NewRegistry()
	registry.Register(v1alpha1.FaultPodKill, executor.NoopHandler{})
	targetNames := make([]string, 0, *targets)
	for i := 0; i < *targets; i++ {
		targetNames = append(targetNames, fmt.Sprintf("target-%d", i+1))
	}

	r := controller.Reconciler{Registry: registry}
	if err := r.Reconcile(context.Background(), &exp, *namespace, targetNames); err != nil {
		return err
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(exp.Status)
}

func runReport(args []string) error {
	fs := flag.NewFlagSet("report", flag.ContinueOnError)
	name := fs.String("name", "chaos-report", "experiment name")
	phase := fs.String("phase", string(v1alpha1.PhaseCompleted), "phase")
	format := fs.String("format", "markdown", "markdown|json")
	if err := fs.Parse(args); err != nil {
		return err
	}

	exp := buildExperiment(*name, false, 100, "", "")
	exp.Status.Phase = v1alpha1.ExperimentPhase(*phase)
	r := report.FromExperiment(exp)

	switch *format {
	case "json":
		buf, err := r.JSON()
		if err != nil {
			return err
		}
		fmt.Println(string(buf))
		return nil
	case "markdown":
		fmt.Println(r.Markdown())
		return nil
	default:
		return fmt.Errorf("unsupported report format: %s", *format)
	}
}
