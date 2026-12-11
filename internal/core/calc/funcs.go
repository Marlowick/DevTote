package calc

import (
	"fmt"
	"math"
	"strconv"
	"time"
)

// call runs the function named name on args.
func call(name string, args []float64) (answer, error) {
	want := func(n int) error {
		if len(args) != n {
			return fmt.Errorf("%s takes %d argument%s, got %d", name, n, plural(n), len(args))
		}
		return nil
	}
	num := func(v float64) (answer, error) { return answer{value: v}, nil }

	switch name {
	case "abs":
		if err := want(1); err != nil {
			return answer{}, err
		}
		return num(math.Abs(args[0]))
	case "sqrt":
		if err := want(1); err != nil {
			return answer{}, err
		}
		if args[0] < 0 {
			return answer{}, fmt.Errorf("sqrt of a negative number")
		}
		return num(math.Sqrt(args[0]))
	case "round":
		if err := want(1); err != nil {
			return answer{}, err
		}
		return num(math.Round(args[0]))
	case "floor":
		if err := want(1); err != nil {
			return answer{}, err
		}
		return num(math.Floor(args[0]))
	case "ceil":
		if err := want(1); err != nil {
			return answer{}, err
		}
		return num(math.Ceil(args[0]))
	case "min":
		if len(args) == 0 {
			return answer{}, fmt.Errorf("min takes at least one argument")
		}
		v := args[0]
		for _, a := range args[1:] {
			v = math.Min(v, a)
		}
		return num(v)
	case "max":
		if len(args) == 0 {
			return answer{}, fmt.Errorf("max takes at least one argument")
		}
		v := args[0]
		for _, a := range args[1:] {
			v = math.Max(v, a)
		}
		return num(v)
	case "pow":
		if err := want(2); err != nil {
			return answer{}, err
		}
		return num(math.Pow(args[0], args[1]))
	case "mod":
		if err := want(2); err != nil {
			return answer{}, err
		}
		if args[1] == 0 {
			return answer{}, errDivideByZero
		}
		return num(math.Mod(args[0], args[1]))
	case "log":
		// Base ten, as a calculator's log key.
		if err := want(1); err != nil {
			return answer{}, err
		}
		if args[0] <= 0 {
			return answer{}, fmt.Errorf("log of a number that is not positive")
		}
		return num(math.Log10(args[0]))
	case "ln":
		if err := want(1); err != nil {
			return answer{}, err
		}
		if args[0] <= 0 {
			return answer{}, fmt.Errorf("ln of a number that is not positive")
		}
		return num(math.Log(args[0]))
	case "exp":
		if err := want(1); err != nil {
			return answer{}, err
		}
		return num(math.Exp(args[0]))
	case "sin", "cos", "tan":
		if err := want(1); err != nil {
			return answer{}, err
		}
		switch name {
		case "sin":
			return num(math.Sin(args[0]))
		case "cos":
			return num(math.Cos(args[0]))
		default:
			return num(math.Tan(args[0]))
		}
	case "sum":
		if len(args) == 0 {
			return answer{}, fmt.Errorf("sum takes at least one argument")
		}
		total := 0.0
		for _, a := range args {
			total += a
		}
		return num(total)
	case "datetime":
		// A timestamp in seconds, as Unix time counts them, read in the
		// computer's own time zone.
		if err := want(1); err != nil {
			return answer{}, err
		}
		at := time.Unix(0, int64(args[0]*float64(time.Second))).Local()
		return answer{value: args[0], text: at.Format("2006-01-02 15:04:05")}, nil
	case "timestamp":
		// With a timestamp, the local time it names; with none, now.
		switch len(args) {
		case 0:
			v := now().Unix()
			return answer{value: float64(v), text: strconv.FormatInt(v, 10)}, nil
		case 1:
			at := time.Unix(0, int64(args[0]*float64(time.Second))).Local()
			return answer{value: args[0], text: at.Format("2006-01-02 15:04:05")}, nil
		default:
			return answer{}, fmt.Errorf("timestamp takes one argument")
		}
	}
	return answer{}, fmt.Errorf("unknown function: %s", name)
}

// plural returns "s" for anything but one.
func plural(n int) string {
	if n == 1 {
		return ""
	}
	return "s"
}
