package main

import (
	"fmt"
	"html/template"
	"log"
	"net/http"
)

type Cliente struct {
	Nome     string
	CPF      string
	Telefone string
	Endereco string
	Numero   string
	Email    string
}

var (
	clientes = map[string][]Cliente{}
)

func mensagemAlerta(message string, alertType string) string {
	return fmt.Sprintf(`<div class="alert %s alert-dismissible fade show" role="alert">
    %s
    <button type="button" class="btn-close" data-bs-dismiss="alert" aria-label="Close"></button>
  </div>`, alertType, message)
}

func clientesSalvos(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		fmt.Fprint(w, mensagemAlerta("Método não autorizado.", "alert-danger"))
		return
	}

	if err := r.ParseForm(); err != nil {
		w.WriteHeader(http.StatusMethodNotAllowed)
		fmt.Fprint(w, mensagemAlerta("Método não autorizado.", "alert-danger"))
		return
	}

	cliente := Cliente{
		Nome:     r.FormValue("nome"),
		CPF:      r.FormValue("cpf"),
		Telefone: r.FormValue("telefone"),
		Endereco: r.FormValue("endereco"),
		Email:    r.FormValue("email"),
	}

	if _, exists := clientes[cliente.CPF]; exists {
		fmt.Fprint(w, mensagemAlerta("CPF já possui cadastro", "alert-danger"))
		return
	}

	clientes[cliente.CPF] = append(clientes[cliente.CPF], cliente)

	w.WriteHeader(http.StatusOK)
	fmt.Fprint(w, mensagemAlerta(fmt.Sprintf("Cliente %s cadastrado!", cliente.Nome), "alert-success"))
}

func main() {
	fmt.Println("Servidor rodando em http://localhost:8080 ")

	h1 := func(w http.ResponseWriter, r *http.Request) {
		tmpl := template.Must(template.ParseFiles("index.html"))

		tmpl.Execute(w, Cliente{})
	}
	http.HandleFunc("/clientesSalvos", clientesSalvos)
	http.HandleFunc(("/"), h1)
	log.Fatal(http.ListenAndServe(":8080", nil))
}
