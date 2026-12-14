// Para começar, devemos criar um package
package main

//Agora a gente importa a lib "fmt" para poder fazer o print
import "fmt"

// Agora criamos a função principal do main
func main() {

	// Este é o comando básico para print
	fmt.Println("Hello, World!")
	// Não se esqueça, para rodar o código, você deve abrir um terminal e utilizar o comando "go run NOME_DO_ARQUIVO.go"

	//	Também podemos fazer o print junto com variáveis
	var numeros int = 20
	fmt.Println(numeros)

}
