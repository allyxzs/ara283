<p align="center"><img src="assets/demo.gif" alt="ARA 283 Saúde em Comunidade em ação" width="820"></p>

<p align="center"><img src="assets/logo.svg" alt="Logo do ARA 283" width="96"></p>

# ARA 283 · Saúde em Comunidade

> **Grupos de apoio e informação confiável, cuidados pela própria comunidade.**
> Local, privado, sem nuvem.

Família **2xx Comunicação & Comunidades** · Go (só biblioteca padrão) ·
servidor apenas em `127.0.0.1:2830`.

> ⚠️ **RESSALVA DE SAÚDE:** este agente organiza grupos e ajuda a desconfiar
> de informação duvidosa — ele **NÃO diagnostica, NÃO prescreve e NÃO
> substitui profissionais de saúde**. Em emergência, ligue **192 (SAMU)**.
> Para orientação, procure a unidade de saúde do seu bairro ou o
> **Disque Saúde 136**. A pontuação da checagem é uma triagem de sinais
> (fonte, autoria, data, promessas milagrosas), nunca um veredito médico:
> na dúvida, confirme sempre nos canais oficiais.

## O que faz

- **Grupos de apoio** ordenados pelo próximo encontro, com membros,
  moderação e vagas — para ninguém perder o encontro da semana.
- **Checagem de informação explicada**: cada informação recebe 0–100 a
  partir de sinais transparentes (+25 fonte oficial, +10 autor
  identificado, +10 data, −30 promessa milagrosa, −15 pressão para
  compartilhar) e a lista de motivos, do mais suspeito ao mais confiável.
- **Painel da comunidade**: membros, encontros na semana e quantas
  informações suspeitas circulam — para a moderação agir onde importa.
- Segredos e e-mails que aparecerem nos textos são **mascarados**.

## Demo (saída real, determinística e offline)

```console
$ ./bin/ara283 demo
Saúde em Comunidade — painel de 2026-12-16
⚠ RESSALVA DE SAÚDE: este agente organiza grupos e ajuda a desconfiar de informação duvidosa — ele NÃO diagnostica, NÃO prescreve e NÃO substitui profissionais de saúde. Em emergência, ligue 192 (SAMU). …

Grupos de apoio: 4 (85 membros, 3 encontros nesta semana)
Informações checadas: 4 (2 confiáveis, 0 cautela, 2 suspeitas)

Checagem de informação (mais suspeitas primeiro):
  [0/100 · suspeito] Chá milagroso cura qualquer doença em 7 dias (áudio repassado)
      −30 promessa milagrosa/cura garantida é sinal clássico de golpe
  [95/100 · confiável] Calendário de vacinação infantil atualizado (Ministério da Saúde)
      +25 fonte oficial (órgão de saúde/universidade)
```

<p align="center"><img src="assets/print.png" alt="Painel verde-escuro e branco do Saúde em Comunidade" width="820"></p>

<p align="center"><img src="assets/grafico.svg" alt="Gráfico da checagem de informação" width="720"></p>

## Como rodar

Requer Go 1.22+ (zero dependências).

```bash
./bin/ara283 demo                          # comunidade fictícia
./bin/ara283 checar exemplo/comunidade.json
./bin/ara283 grafico assets/grafico.svg    # gráfico determinístico
./bin/ara283 serve                         # http://127.0.0.1:2830
make check                                 # vet + testes + demo + gráfico
```

Formato de entrada (veja `exemplo/comunidade.json`): objeto com `grupos`
(`nome`, `tema`, `membros`, `proximo_encontro_dias`, `moderador`,
`vagas`) e `informacoes` (`titulo`, `fonte`, `afirmacao`,
`fonte_oficial`, `autor_identificado`, `tem_data`,
`promessa_milagrosa`, `pede_compartilhar_urgente`).

## API local

| Rota | Descrição |
|---|---|
| `GET /` | página verde-escuro/branco de grupos e checagem |
| `GET /api/health` | `{"ok":true,"agente":"ara283","porta":2830}` |
| `GET /api/demo` | painel da comunidade fictícia (com a ressalva) |
| `POST /api/checar` | checa o JSON enviado e devolve o painel |

## Testes

```bash
go test ./... -count=1
```

Cobrem a pontuação e os motivos da checagem, a ressalva, o mascaramento,
a validação, a determinística do gráfico e o servidor
(health, página, demo e POST).

## Privacidade

Tudo roda na sua máquina: sem rede externa, sem CDN, sem telemetria e sem
contas. Grupos e informações da demo e do exemplo são fictícios. Nenhum
dado de saúde de ninguém precisa sair de `127.0.0.1` — e não sai.

## Licença

MIT © 2026 allyxzs — veja [LICENSE](LICENSE).
