# Changelog

## 1.0.0 — 2026-12-16

- Primeira versão do ARA 840 — Stop Motion (família 8xx Criação & Mídia).
- Núcleo Go só com biblioteca padrão: plano de captura quadro a
  quadro (quatro ações, câmera fixa/pan/zoom, onion skin), poses-chave
  com notas de animação, checagem de continuidade pelo deslocamento
  entre quadros, tempo de captura estimado e checklist de mesa.
- Storyboard SVG de 6 painéis com fantasma onion da pose anterior e
  gráfico de trajetória/deslocamento, determinísticos.
- CLI: `demo`, `plano`, `storyboard`, `grafico`, `serve`.
- Interface web em mesa de animação (127.0.0.1:8400): cenário de
  papelão, boneco de massinha com fantasmas, câmera em tripé com REC,
  claquete e prancheta — captura quadro a quadro de verdade.
