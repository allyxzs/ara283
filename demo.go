package main

// Comunidade fictícia fixa para a demo determinística offline.
func dadosDemo() Entrada {
	return Entrada{
		Grupos: []Grupo{
			{Nome: "Caminhada do bairro", Tema: "atividade física", Membros: 34,
				ProximoEncontroEm: 2, Moderador: "Dona Cida", Vagas: 10},
			{Nome: "Mães e bebês", Tema: "maternidade", Membros: 18,
				ProximoEncontroEm: 4, Moderador: "Enf. Paula", Vagas: 4},
			{Nome: "Viver sem cigarro", Tema: "cessação do tabagismo", Membros: 12,
				ProximoEncontroEm: 6, Moderador: "Seu Jorge", Vagas: 8},
			{Nome: "Cuidadores em rede", Tema: "cuidado de idosos", Membros: 21,
				ProximoEncontroEm: 11, Moderador: "Rita", Vagas: 6},
		},
		Informacoes: []Informacao{
			{Titulo: "Calendário de vacinação infantil atualizado",
				Fonte: "Ministério da Saúde", Afirmacao: "Novas datas por faixa etária",
				FonteOficial: true, AutorIdentificado: true, TemData: true},
			{Titulo: "Chá milagroso cura qualquer doença em 7 dias",
				Fonte: "áudio repassado", Afirmacao: "Cura garantida, compartilhe já",
				PromessaMilagrosa: true, PedeCompartilhar: true},
			{Titulo: "Mutirão de exames no posto do bairro",
				Fonte: "cartaz da unidade de saúde", Afirmacao: "Sábado, das 8h às 12h",
				AutorIdentificado: true, TemData: true},
			{Titulo: "Remédio caseiro substitui o tratamento",
				Fonte: "perfil sem nome", Afirmacao: "Pare o remédio e use só isto",
				PromessaMilagrosa: true},
		},
	}
}
