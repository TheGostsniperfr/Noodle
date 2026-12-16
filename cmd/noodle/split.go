package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/TheGostsniperfr/Noodle/internal/house"
	"github.com/TheGostsniperfr/Noodle/internal/lint"
	"github.com/TheGostsniperfr/Noodle/internal/model"
	"github.com/TheGostsniperfr/Noodle/internal/resolve"
)

type renderFlags struct {
	set                     *flag.FlagSet
	view, out, icons, theme *string
	phase                   *string
	slide                   *bool
}

func newRenderFlags() renderFlags {
	fs := flag.NewFlagSet("render", flag.ContinueOnError)
	return renderFlags{
		set:   fs,
		view:  fs.String("view", "", "view id, the file stem in views/ (optional when the system has one view)"),
		out:   fs.String("o", "", "output .drawio path (lint only when empty)"),
		icons: fs.String("icons", "", "comma-separated directories of extra <name>.svg icons"),
		theme: fs.String("theme", "dark", "dark or light"),
		slide: fs.Bool("slide", false, "drawing only, cropped to its content: no header, cards or notes"),
		phase: fs.String("phase", "", "draw a topology view at this phase of the model, over the view's own phase (ADR-0031)"),
	}
}

// renderCommand is "noodle render DIR [-view ID]": a system directory in the v1alpha1
// format (ADR-0007). Flags may come before or after DIR.
func renderCommand(args []string) error {
	opts := newRenderFlags()
	fs := opts.set
	viewID, out, icons, themeName, slide := opts.view, opts.out, opts.icons, opts.theme, opts.slide
	var dirs []string
	for len(args) > 0 {
		if err := fs.Parse(args); err != nil {
			return err
		}
		if fs.NArg() == 0 {
			break
		}
		dirs = append(dirs, fs.Arg(0))
		args = fs.Args()[1:]
	}
	if len(dirs) != 1 {
		return fmt.Errorf("usage: noodle render DIR [-view ID] [-phase P] [-o out.drawio] [-theme dark|light] [-icons DIR[,DIR]]")
	}
	set, err := newIconSet(splitList(*icons))
	if err != nil {
		return err
	}
	th, err := house.ThemeByName(*themeName)
	if err != nil {
		return err
	}
	s, _, err := loadSystem(dirs[0])
	if err != nil {
		return err
	}
	id := *viewID
	if id == "" {
		if ids := s.ViewIDs(); len(ids) == 1 {
			id = ids[0]
		} else {
			return fmt.Errorf("%s has %d views, pick one with -view: %s", dirs[0], len(ids), strings.Join(ids, ", "))
		}
	}
	v, ok := s.Views[id]
	if !ok {
		return fmt.Errorf("resolve: no view %q in %s", id, dirs[0])
	}
	if *opts.phase != "" || v.Phase != "" {
		if s, err = atPhase(s, id, *opts.phase); err != nil {
			return err
		}
	}
	if v.Type == "sequence" {
		return renderSequenceView(s, id, *out, th, set)
	}
	spec, err := resolve.View(s, id)
	if err != nil {
		return err
	}
	return lintAndRender(spec, *out, th, set, *slide)
}

// atPhase projects the system to the phase a view is drawn at, and checks the
// projection, so a finding names what the phase lacks (ADR-0031).
func atPhase(s *model.System, id, phase string) (*model.System, error) {
	p, err := s.AtPhase(id, phase)
	if err != nil {
		return nil, err
	}
	if findings := model.Check(p); len(findings) > 0 {
		for _, f := range findings {
			fmt.Fprintf(os.Stderr, "check: %s\n", f)
		}
		return nil, fmt.Errorf("%d check finding(s) in the projection of %s", len(findings), id)
	}
	return p, nil
}

// renderSequenceView lints the participant boxes only: rows and columns are computed,
// so labels and arrows cannot collide (ADR-0007).
func renderSequenceView(s *model.System, id, out string, th *house.Theme, icons *iconSet) error {
	seq, err := resolve.Sequence(s, id)
	if err != nil {
		return err
	}
	findings := lint.Lint(&seq.Frame)
	for _, f := range findings {
		fmt.Fprintf(os.Stderr, "lint: %-28s %s\n", f.Where, f.Msg)
	}
	if len(findings) > 0 {
		return fmt.Errorf("%d lint finding(s)", len(findings))
	}
	if out == "" {
		return nil
	}
	r := &renderer{th: th, icons: icons, cache: map[string]string{}}
	xml, err := r.renderSequence(seq)
	if err != nil {
		return err
	}
	return os.WriteFile(out, []byte(xml), 0o644)
}
