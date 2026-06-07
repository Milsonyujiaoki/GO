package highorder


func Somar(a int) func(b int) int {
	return func(b int) int {
		return a + b
	}
}
