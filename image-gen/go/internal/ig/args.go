package ig

import (
	"fmt"
	"strings"
)

// optSpec describes one string/boolean option, like util.parseArgs options.
type optSpec struct {
	name, short string
	boolean     bool
	def         string
}

type parsed struct {
	vals map[string]string
	set  map[string]bool
	pos  []string
}

func (p *parsed) get(n string) string { return p.vals[n] }
func (p *parsed) has(n string) bool   { return p.set[n] }

// parseArgs mimics node's util.parseArgs (strict, allowPositionals):
// --name value, --name=value, -s value, -svalue, and "--" ending options.
// An unknown option or a missing value is an error (the JS throws, exit 1).
func parseArgs(args []string, specs []optSpec) (*parsed, error) {
	p := &parsed{vals: map[string]string{}, set: map[string]bool{}}
	byLong := map[string]optSpec{}
	byShort := map[string]optSpec{}
	for _, s := range specs {
		byLong[s.name] = s
		if s.short != "" {
			byShort[s.short] = s
		}
		p.vals[s.name] = s.def
	}
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "--":
			p.pos = append(p.pos, args[i+1:]...)
			return p, nil
		case strings.HasPrefix(a, "--"):
			name, val, hasVal := strings.Cut(a[2:], "=")
			s, ok := byLong[name]
			if !ok {
				return nil, fmt.Errorf("Unknown option '--%s'", name)
			}
			if err := assign(p, s, val, hasVal, args, &i, "--"+name); err != nil {
				return nil, err
			}
		case strings.HasPrefix(a, "-") && len(a) > 1:
			s, ok := byShort[a[1:2]]
			if !ok {
				return nil, fmt.Errorf("Unknown option '%s'", a[:2])
			}
			rest := a[2:]
			if !s.boolean && rest != "" {
				if err := assign(p, s, rest, true, args, &i, a[:2]); err != nil {
					return nil, err
				}
			} else if err := assign(p, s, "", false, args, &i, a[:2]); err != nil {
				return nil, err
			}
		default:
			p.pos = append(p.pos, a)
		}
	}
	return p, nil
}

func assign(p *parsed, s optSpec, val string, hasVal bool, args []string, i *int, shown string) error {
	p.set[s.name] = true
	if s.boolean {
		p.vals[s.name] = "true"
		return nil
	}
	if !hasVal {
		if *i+1 >= len(args) {
			return fmt.Errorf("Option '%s' argument missing", shown)
		}
		*i++
		val = args[*i]
	}
	p.vals[s.name] = val
	return nil
}
