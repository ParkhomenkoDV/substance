# Substance

![](./assets/images/substance.jpg)

Describe anything.

## Install

### Python
```bash
pip install --upgrade git+https://github.com/ParkhomenkoDV/substance.git@main
```
[requirements](./requirements.txt)

### Go
```bash
go get github.com/ParkhomenkoDV/substance
```

## Project structure
```
substance/
|--- docs/ 
|--- examples/  
|--- assets/images/  
|--- substance/  
|    |--- substance.py
|    |--- substance.go
|    |--- hardness/ 
|         |--- hardness.py
|         |--- hardness.go
|--- .gitignore
|--- README.md  
|--- requirements.txt
|--- setup.py

```

# Benchmarks

## Python
```
------------------------------------------------------------------ benchmark: 7 tests ------------------------------------------------------------------
Name (time in us)                          Mean                Min                Max            StdDev             Median            Rounds    Outliers
--------------------------------------------------------------------------------------------------------------------------------------------------------
test_hardness_init                      21.2183 (556.93)   19.4170 (580.23)   32.3750 (84.30)    1.3526 (537.68)   21.6670 (574.23)     2508      776;49
test_substance_deepcopy                  2.4506 (64.32)     2.0830 (62.24)    56.5840 (147.34)   0.4594 (182.63)    2.4580 (65.14)     71644  2077;16225
test_substance_getattr[composition]      0.0382 (1.00)      0.0335 (1.0)       0.5420 (1.41)     0.0034 (1.33)      0.0381 (1.01)     198373  8669;18424
test_substance_getattr[functions]        0.0381 (1.0)       0.0335 (1.0)       0.4580 (1.19)     0.0028 (1.12)      0.0377 (1.0)      193535  9594;17382
test_substance_getattr[name]             0.0382 (1.00)      0.0335 (1.00)      0.3840 (1.0)      0.0025 (1.0)       0.0379 (1.00)     198373 10860;22031
test_substance_getattr[parameters]       0.0381 (1.00)      0.0336 (1.00)      0.3889 (1.01)     0.0026 (1.03)      0.0379 (1.00)     198337 10143;13307
test_substance_init                      1.3463 (35.34)     1.1250 (33.62)    40.8340 (106.33)   0.3014 (119.81)    1.3340 (35.35)    102564   2765;5171
--------------------------------------------------------------------------------------------------------------------------------------------------------
```

## Go
```
goos: darwin
goarch: arm64
pkg: github.com/ParkhomenkoDV/substance/substance
cpu: Apple M4
BenchmarkNewFunction-10         654616272                1.716 ns/op           0 B/op          0 allocs/op
BenchmarkFunctionCall-10        25568181                45.98 ns/op            0 B/op          0 allocs/op
BenchmarkNewSubstance-10        661976134                1.844 ns/op           0 B/op          0 allocs/op
BenchmarkSubstanceC-10          235323417                5.098 ns/op           0 B/op          0 allocs/op
BenchmarkSubstanceP-10          232554758                5.136 ns/op           0 B/op          0 allocs/op
BenchmarkSubstanceF-10          14697319                82.52 ns/op            0 B/op          0 allocs/op
BenchmarkSubstanceString-10      1601332               747.8 ns/op          1056 B/op         30 allocs/op
```
```
goos: darwin
goarch: arm64
pkg: github.com/ParkhomenkoDV/substance/substance/hardness
cpu: Apple M4
BenchmarkHardness-10             5585275               214.8 ns/op           256 B/op          2 allocs/op
BenchmarkUnmarshalTable-10          2990            393208 ns/op           65792 B/op          8 allocs/op
```