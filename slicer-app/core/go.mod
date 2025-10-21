module metaslicer.local/core

go 1.21

require (
	github.com/furstenheim/go-convex-hull-2d v0.0.0-20181121204724-08788ab09726
	github.com/google/go-cmp v0.5.9
	github.com/hschendel/stl v1.0.4
	github.com/spf13/pflag v1.0.5
	metaslicer.local/clipper v0.0.0
)

require (
	github.com/ctessum/geom v0.2.12 // indirect
	github.com/stretchr/testify v1.11.1 // indirect
)

replace metaslicer.local/core => ./

replace metaslicer.local/clipper => github.com/aligator/go.clipper v0.0.0-20200424185851-fc8a51077d44
