package greetings

import (
	"regexp"
	"testing"
)

// puntero de tipo testing
func TestHelloName(t *testing.T) {
	name := "Juan"
	want := regexp.MustCompile(`\b` + name + `\b`) //regex para buscar el nombre en el mensaje
	msg, err := Hello("Juan")
	if !want.MatchString(msg) || err != nil { //si el mensaje no contiene el nombre o hay un error, se lanza un error
		//t.Errorf(`Hello("Juan") = %q, %v, want match for %#q, nil`, msg, err, want)
		t.Fatalf(`Hello("Juan") = %q, %v,deberia contener %#q, nil`, msg, err, want)
	}
}

func TestHelloEmpty(t *testing.T) {
	msg, err := Hello("")
	if msg != "" || err == nil {
		t.Fatalf(`Hello("") = %q, %v, deberia ser "" y un error`, msg, err)
	}
}
