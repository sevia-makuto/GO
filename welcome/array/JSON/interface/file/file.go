package file

import "fmt"

type Read interface {
	Read() string
}
type Write interface {
	Write() string
}

func processReader(r Read) {
	fmt.Println(r.Read())
}
