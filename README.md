# ARA 840 — Stop Motion

![Demonstração da mesa de animação](assets/demo.gif)

<img src="assets/logo.svg" width="96" align="left" alt="Logo do ARA 840">

**Quadro a quadro, com objetos reais — e o plano antes da primeira foto.**

Stop motion é paciência com método: mover o boneco um pouquinho,
fotografar, repetir 48 vezes para 4 segundos de filme. O ARA 840
monta o **plano de captura** antes de você sentar à mesa: quantos
quadros, quais poses-chave, quanto o boneco anda por quadro
(continuidade), quanto tempo de mesa isso leva e o checklist para
não perder a cena. Tudo local, em Go só com a biblioteca padrão.

![Mesa de animação do ARA 840](assets/print.png)

## O que ele faz

- **Plano de captura completo**: quadros a partir de duração × fps,
  resolução, onion skin (quadros fantasma de referência), câmera
  fixa/pan/zoom e tempo estimado de mesa a partir dos seus segundos
  por quadro.
- **Quatro ações com poses de verdade**: `caminhar` (passos com
  balanço de braços), `pular` (squash nas pontas), `dancar` e
  `voar` — cada pose tem posição, rotação, squash e ângulo de braço.
- **Poses-chave com nota de animação**: inicial, antecipação, ação
  principal, desaceleração e pose final segurada — os princípios
  clássicos escritos no plano.
- **Checagem de continuidade**: deslocamento máximo e médio por
  quadro (% da tela) classificado como suave, aceitável ou picotada,
  com avisos práticos (fps baixo, sem onion skin, câmera em movimento).
- **Storyboard em SVG** com 6 painéis, fantasma onion da pose
  anterior em cada painel e o número/tempo de cada quadro.
- **Checklist de mesa**: tripé travado, luz constante, disparador
  remoto, fita de marcação, quadros de segurança e claquete.

## Exemplo real (demo offline, valores conferidos)

"O boneco atravessa a mesa": caminhar, 4 s a 12 fps, 1280×720,
onion skin 2, câmera fixa, 40 s por quadro:

| Medida | Valor |
|---|---|
| Quadros | **48** (4,0 s de filme) |
| Deslocamento máximo | **2,89%** da tela por quadro |
| Deslocamento médio | **2,00%** por quadro |
| Continuidade | **suave** |
| Tempo de captura estimado | **32 min** de mesa |
| Poses-chave | quadros 0 · 9 · 19 · 28 · 38 · 47 |

![Trajetória e deslocamento por quadro](assets/grafico.svg)

## Como rodar

Só Go 1.22+ da biblioteca padrão — nenhuma dependência.

```bash
./bin/ara840 demo                                     # demonstração offline
./bin/ara840 plano exemplo/cena.json                  # plano + checklist
./bin/ara840 plano exemplo/cena.json --json           # idem, em JSON
./bin/ara840 storyboard exemplo/cena.json storyboard.svg
./bin/ara840 grafico                                  # regera assets/grafico.svg
./bin/ara840 serve                                    # http://127.0.0.1:8400
```

A configuração é um JSON simples (`exemplo/cena.json`): `titulo`,
`acao` (`caminhar`/`pular`/`dancar`/`voar`), `duracao_segundos`,
`fps` (1–30), `largura`/`altura`, `onion_skin` (0–5), `camera`
(`fixa`/`pan`/`zoom`) e `segundos_por_quadro`.

## Interface web

Em `http://127.0.0.1:8400` (só localhost) fica a **mesa de
animação**: tampo de madeira, cenário de papelão pintado com fitas
de marcação, boneco de massinha com **fantasmas de onion skin** dos
quadros anteriores, câmera em tripé com REC piscando e visor de
quadro, claquete e prancheta com o plano. Aperte **CAPTURAR QUADRO**
para avançar foto a foto (com flash) ou **TOCAR A CENA** para ver o
filme — sem interpolação suave, porque é stop motion.

## API local

| Rota | O que devolve |
|---|---|
| `GET /api/health` | `{"ok":true,"agente":"ara840","porta":8400,...}` |
| `GET /api/demo` | plano da demo em JSON |
| `POST /api/plano` | corpo = configuração JSON → plano em JSON |

## Testes

```bash
make check   # go vet + go test + gráfico byte a byte + demo/plano/storyboard
```

11 testes cobrem a demo conferida, poses-chave, as quatro ações
dentro da tela, continuidade picotada, validação, storyboard e
gráfico determinísticos e o servidor (health/demo/POST/página).

## Privacidade

Tudo roda local: o servidor escuta só em `127.0.0.1`, sem log de
acesso, sem CDN, sem telemetria. Nenhum quadro sai da mesa.

## Licença

MIT — Copyright (c) 2026 allyxzs. Veja [LICENSE](LICENSE).
