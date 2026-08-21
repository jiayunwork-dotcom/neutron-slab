package main

import (
	"errors"
	"flag"
	"fmt"
	"os"

	"neutron-slab/internal/engine"
)

const usage = `neutron-slab: single-group neutron diffusion criticality for a bare slab.

The slab is a one-dimensional plate of full thickness t with zero-flux
boundaries at x = +/- t/2. Given the diffusion coefficient D (cm), the
absorption cross section Sigma_a (1/cm) and the production cross section
nu*Sigma_f (1/cm), the tool reports the material buckling B_m^2, the
geometric buckling B_g^2, the infinite multiplication factor k_inf and the
effective multiplication factor k_eff = k_inf / (1 + L^2 B_g^2) with
L^2 = D / Sigma_a, then classifies the slab as subcritical, critical or
supercritical.

Units are pinned to cm and 1/cm. A barn-based microscopic cross section can
be converted with 1 barn = 1e-24 cm^2 (see internal/units and README).

commands:
  keff  [-json] <input.json>         print the analytic criticality summary
  flux  [-points n] <input.json>     print the fundamental-mode flux profile
  eigen [-cells n] <input.json>      solve the diffusion eigenvalue problem on
                                    a finite-difference grid and compare the
                                    numeric k with the analytic k_eff
  verify [-cells n] <input.json>     check the pinned cross rules on the input
  help                              show this message

Illegal inputs (D <= 0, Sigma_a <= 0, nu*Sigma_f < 0, thickness <= 0) are
reported on stderr and exit non-zero.
`

func main() {
	if len(os.Args) < 2 {
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}
	var err error
	switch os.Args[1] {
	case "keff":
		err = runKeff(os.Args[2:])
	case "flux":
		err = runFlux(os.Args[2:])
	case "eigen":
		err = runEigen(os.Args[2:])
	case "verify":
		err = runVerify(os.Args[2:])
	case "help", "-h", "--help":
		fmt.Print(usage)
		return
	default:
		fmt.Fprintf(os.Stderr, "neutron-slab: unknown command %q\n\n%s", os.Args[1], usage)
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "neutron-slab: %v\n", err)
		os.Exit(1)
	}
}

func loadInput(path string) (engine.Input, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return engine.Input{}, fmt.Errorf("read input: %w", err)
	}
	var in engine.Input
	if err := engine.Decode(data, &in); err != nil {
		return engine.Input{}, fmt.Errorf("parse input: %w", err)
	}
	return in, nil
}

func runKeff(args []string) error {
	fs := flag.NewFlagSet("keff", flag.ContinueOnError)
	asJSON := fs.Bool("json", false, "print the result as a JSON document")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 1 {
		return errors.New("keff needs exactly one input JSON file")
	}
	in, err := loadInput(fs.Arg(0))
	if err != nil {
		return err
	}
	res, err := engine.Run(in)
	if err != nil {
		return err
	}
	if *asJSON {
		out, err := engine.MarshalJSONResult(res)
		if err != nil {
			return err
		}
		fmt.Println(out)
		return nil
	}
	fmt.Print(res.Report())
	return nil
}

func runFlux(args []string) error {
	fs := flag.NewFlagSet("flux", flag.ContinueOnError)
	points := fs.Int("points", 21, "number of samples across [-t/2, t/2]")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 1 {
		return errors.New("flux needs exactly one input JSON file")
	}
	in, err := loadInput(fs.Arg(0))
	if err != nil {
		return err
	}
	out, err := engine.RunFlux(in, *points)
	if err != nil {
		return err
	}
	fmt.Print(out)
	return nil
}

func runEigen(args []string) error {
	fs := flag.NewFlagSet("eigen", flag.ContinueOnError)
	cells := fs.Int("cells", 400, "number of grid cells")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 1 {
		return errors.New("eigen needs exactly one input JSON file")
	}
	in, err := loadInput(fs.Arg(0))
	if err != nil {
		return err
	}
	out, err := engine.RunEigen(in, *cells)
	if err != nil {
		return err
	}
	fmt.Print(out)
	return nil
}

func runVerify(args []string) error {
	fs := flag.NewFlagSet("verify", flag.ContinueOnError)
	cells := fs.Int("cells", 800, "number of grid cells for the numeric cross check")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 1 {
		return errors.New("verify needs exactly one input JSON file")
	}
	in, err := loadInput(fs.Arg(0))
	if err != nil {
		return err
	}
	out, err := engine.VerifyReport(in, *cells)
	if err != nil {
		return err
	}
	fmt.Print(out)
	return nil
}
