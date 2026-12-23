package substance

import "testing"

// Бенчмарк создания вещества
func BenchmarkNewSubstance(b *testing.B) {
	// Подготавливаем данные ДО цикла бенчмарка
	params := make(map[string]float64, 100)
	for j := range 100 {
		name := string(rune('A' + j%26))
		params[name] = float64(j)
	}

	funcs := make(Functions, 20)
	for j := range 20 {
		funcName := string(rune('A' + j%26))
		// Внимание: захват переменной j в замыкании!
		funcs[funcName] = Function{
			Name: funcName,
			Func: func(ps Parameters) float64 {
				var sum float64
				for _, v := range ps {
					sum += v
				}
				return sum
			},
		}
	}

	for b.Loop() {
		substance := Substance{
			Name:       "Complex",
			Parameters: params,
			Functions:  funcs,
		}
		_ = substance
	}
}

// Бенчмарк для метода C
func BenchmarkSubstanceC(b *testing.B) {
	composition := make(map[string]float64)
	for i := range 100 {
		compName := string(rune('A'+i%26)) + string(rune('0'+i/26))
		composition[compName] = 1.0 / 100.0
	}

	substance := Substance{
		Name:        "Bench",
		Composition: composition,
		Parameters:  make(Parameters),
		Functions:   make(Functions),
	}

	// Запоминаем ключ для поиска
	var key string
	for k := range composition {
		key = k
		break
	}

	for b.Loop() {
		_ = substance.C(key)
	}
}

// Бенчмарк получения параметров
func BenchmarkSubstanceP(b *testing.B) {
	params := make(map[string]float64)
	for i := range 100 {
		name := string(rune('A' + i%26))
		params[name] = float64(i)
	}

	substance := Substance{
		Name:       "Benchmark",
		Parameters: params,
		Functions:  make(Functions),
	}

	for b.Loop() {
		_ = substance.P("A")
	}
}

// Бенчмарк получения и вызова функций
func BenchmarkSubstanceF(b *testing.B) {
	params := map[string]float64{
		"a": 1.0,
		"b": 2.0,
		"c": 3.0,
	}

	functions := make(Functions)
	for i := range 20 {
		funcName := string(rune('A' + i%26))
		functions[funcName] = Function{
			Name: funcName,
			Func: func(ps Parameters) float64 {
				sum := 0.0
				for _, v := range ps {
					sum += v
				}
				return sum
			},
			Args: NewFuncArgs("a", "b", "c"),
		}
	}

	substance := Substance{
		Name:       "Benchmark",
		Parameters: params,
		Functions:  functions,
	}

	for b.Loop() {
		fn := substance.F("A")
		_ = fn.Call(params)
	}
}

// Представление вещества: сборка строки и сортировка имен.
func BenchmarkSubstanceString(b *testing.B) {
	substance := &Substance{
		Name:        "Complex",
		Composition: map[string]float64{"H2O": 0.8, "NaCl": 0.15, "C2H5OH": 0.05},
		Parameters:  Parameters{"m": 50, "p": 101_325, "t": 300},
		Functions: Functions{
			"gc": Function{Name: "gc", Func: func(ps Parameters) Parameter { return 287.3 }},
			"hcp": Function{
				Name: "hcp",
				Func: func(ps Parameters) Parameter { return ps["t"] + 3 },
				Args: NewFuncArgs("p", "t"),
			},
		},
	}

	b.ReportAllocs()
	for b.Loop() {
		_ = substance.String()
	}
}
