package greetings

import (
	"errors"
	"fmt"
	"math/rand"
)

func Hello(name string) (string, error) {

	if name == "" {
		return "", errors.New("Nombre vacio")
	}

	message := fmt.Sprintf(randomFormat(), name)
	return message, nil
}

func Hellos(names []string) (map[string]string, error) {
	messages := make(map[string]string) // creamos un mapa de strings para almacenar los mensajes
	for _, name := range names {
		message, err := Hello(name)
		if err != nil {
			return nil, err
		}
		messages[name] = message
	}
	return messages, nil
}

// Devolvemos un saludo aleatorio desde un slice de strings
func randomFormat() string {
	formats := []string{
		"Hola, %v. ¡Bienvenido!",
		"¡Que bueno verte, %v!",
		"¡Saludos, %v! Que bueno verte.",
	}
	return formats[rand.Intn(len(formats))]
}
