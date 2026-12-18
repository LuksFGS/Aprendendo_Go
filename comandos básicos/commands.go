// Para começar, devemos criar um package
package main
// Não se esqueça, para rodar o código, você deve abrir um terminal e utilizar o comando "go run NOME_DO_ARQUIVO.go" 
//Agora a gente importa a lib "fmt" para poder fazer o print
import "fmt"

// Agora criamos a função principal, neste caso ele é o main, vou usar ele para chamar as outras funções
func main() {

	// Podemos facilmente chamar uma função, apenas colocamos ela aqui e pronto
	print()
	//	Também podemos fazer o print junto com variáveis
	var numeros int = 20
	fmt.Println(numeros)

	// Podemos facilitar a escrita de váriaveis com o uso do := no lugar do var
	varSubstituido := "O var foi substituido por :="
	fmt.Println(varSubstituido)

	// Para printar algo de  
}
func print() {

	//Vamos iniciar está parte
	// Este é o comando básico para print
	fmt.Println("Hello, World!")
	
}