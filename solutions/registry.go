package solutions

var reg = make(map[string]DaySols)

type DaySols struct {
	Part1 func()
	Part2 func()
}

func Register(day string, sols DaySols) {
	reg[day] = sols
}

func Dispatch(day, part string) {
	sols, ok := reg[day]
	if !ok {
		panic("unregistered day")
	}
	switch part {
	case "1":
		sols.Part1()
	case "2":
		sols.Part2()
	default:
		panic("invalid part")
	}
}
