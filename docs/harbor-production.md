# Harbor · registro de implementação e validação

Os testes usam a mesma cena e a mesma resolução de saída. Os números de uma captura offline não medem apresentação no monitor. Um vídeo codificado a 60 Hz também não mede desempenho.

## Renderização em 1080p

A referência inicial foi medida em Vulkan, GeForce RTX 3070 Ti, driver 620.85.02, 3.202 instâncias. Os comandos abaixo rodam na raiz do workspace. Os resultados incluem o trabalho da simulação, preparação, espera pela GPU e leitura final. O primeiro quadro fica fora das estatísticas. Os percentis usam o método do posto mais próximo.

```sh
GOD3_GFX_BACKEND=vulkan go run ./harbor -view timelapse -frames 2161 -out /tmp/harbor-day.png
GOD3_GFX_BACKEND=vulkan go run ./harbor -view timelapse -frames 2161 -out /tmp/harbor-gi.png -gi
GOD3_GFX_BACKEND=vulkan go run ./harbor -view timelapse -frames 49 -profile -out /tmp/harbor-profile.png
GOD3_GFX_BACKEND=vulkan go run ./harbor -timelapse -duration 36s
```

| Medição intermediária | Quadros | FPS médio | p50 ms | p95 ms | p99 ms | Máximo ms |
|---|---:|---:|---:|---:|---:|---:|
| Inicial, MSAA 4×, dia | 360 | 43,2 | 11,92 | 51,71 | 59,34 | 61,55 |
| Espera por submissão, MSAA 4× | 360 | 47,6 | 20,52 | 29,67 | 32,43 | 62,77 |
| Espera por submissão, TAA | 360 | 78,5 | 11,78 | 18,96 | 19,88 | 35,46 |
| Atualização de reflexos, vento e ondas, dia | 360 | 89,6 | 11,30 | 14,06 | 15,09 | 34,83 |
| Mesma versão, caminhada | 360 | 95,8 | 10,77 | 12,29 | 12,88 | 21,82 |
| Dia completo, padrão | 2160 | 91,0 | 11,28 | 14,20 | 14,79 | 34,51 |
| Dia completo, GI simplificada | 2160 | 77,5 | 12,83 | 15,56 | 16,99 | 42,62 |

No ciclo longo sem janela, 1 intervalo excedeu 16,67 ms no padrão e 44 excederam o limite com GI. O máximo inclui a drenagem da fila e a cópia final da imagem. A duração da simulação e extração caiu de 5,221 para 2,186 ms no perfil de 48 quadros. Na mesma amostra a GPU passou de 12,437 para 4,294 ms nos opacos e de 3,084 para 2,726 ms nas sombras. A leitura síncrona de timestamps serializa trabalho. Use o perfil para comparar etapas, sem somar suas médias para estimar FPS.

A primeira janela virtual Xvfb, sem DRI3, atingiu 19,8 extrações/s. O primeiro teste Wayland com a espera do compositor atingiu 46,9 extrações/s. Medições posteriores usam intervalos entre retornos de apresentação, que ainda podem diferir da varredura física no monitor.

### Implementação

- O dispositivo aguarda o índice da submissão mais antiga necessária por semáforo de linha do tempo no Vulkan. Backends sem suporte usam a barreira completa.
- O modo padrão usa TAA com identificação persistente de casco, velas e copas, resolução nativa e AF 8×. Apenas nuvens e névoa usam reconstrução a meia resolução por eixo. O modo `-reference` usa MSAA 4×, atmosfera integral e cubos de 256 px.
- `Environment.SkyRefreshFrames` limita a convolução do céu procedural animado. O céu visível continua sendo avaliado em cada quadro. A rua usa uma sonda de 128 px a cada 11 quadros durante o ciclo. Trocas de HDR, pedidos explícitos e pausas têm prioridade.
- Mudanças de LOD rígidas invalidam os volumes alterados. `WindShadowFrames` permite adiar o vento de folhagem estacionária nas luzes locais. No Harbor o atraso máximo é de um quadro. O sol e as mudanças de transformação têm prioridade.
- `OceanConfig.Workers` divide linhas independentes da malha. As funções de fundo e linha d’água precisam aceitar execução simultânea. A escrita de GPU ocorre na thread de renderização.

## Iluminação global e reflexos

O modo `-gi` calcula dois segmentos por raio, com 24 raios e até 16 atualizações de sonda por quadro. O Harbor fornece 132 instâncias simplificadas em `FramePacket.GIProxies`, incluindo os volumes móveis dos dois cascos. As malhas visíveis, sombras diretas e reflexos planares continuam detalhados. Tecidos e objetos pequenos não participam do cálculo simplificado. A iluminação indireta demora a reagir a mudanças rápidas. Use `-gi -reference` para traçar a cena completa com 32 raios e 32 atualizações. A captura espera a grade inicial. Uma lista vazia de substitutos usa a geometria original.

## Harbor com a costa e os materiais 2K

Antes do ajuste final das sombras, a cena já tinha 3.566 instâncias neste enquadramento e 49 células residentes. A câmera da rua permanece fixa em `-view timelapse`. A caminhada usa `-view lane -frames 721`, sem definir a hora. A GPU, o driver, a resolução e o método de medição são os da primeira tabela. O período de simulação é de 1/60 s por quadro nas capturas. A taxa de processamento mede tempo de relógio. A gravação de vídeo faz uma leitura por quadro e fica fora dos testes de desempenho.

| Cena sem janela | FPS médio | p50 ms | p95 ms | p99 ms | Máximo ms | Acima de 16,67 ms |
|---|---:|---:|---:|---:|---:|---:|
| Dia inteiro, padrão | 95,9 | 10,66 | 13,53 | 14,32 | 32,88 | 1 / 2.160 |
| Dia inteiro com GI | 80,7 | 12,38 | 15,28 | 16,91 | 41,59 | 30 / 2.160 |
| Caminhada | 96,9 | 10,51 | 12,09 | 14,09 | 23,56 | 2 / 720 |

O perfil separado de 48 quadros mediu 2,482 ms de CPU para simular e montar a cena, 0,798 ms para codificar as sombras e 1,874 ms de GPU para desenhá-las. A GPU gastou 4,458 ms nos opacos, 1,333 ms na oclusão ambiente e 1,306 ms na passagem de mapeamento de tons. Os tempos de espera por submissões na execução comum foram 5,30 ms por quadro no dia e 6,62 ms com GI. Essas esperas se sobrepõem ao trabalho da GPU.

A rotação da copa em torno de um ponto fixo permite que a sombra de uma luz local espere até o quadro seguinte. Os limites da posição anterior e da nova entram no teste. Uma translação do tronco, mudança de opacidade, troca de luz ou a sombra solar têm atualização imediata. Isso reduziu as páginas desenhadas de 97.089 para 65.272 e elevou as reaproveitadas de 15.231 para 47.048 no mesmo ciclo. O céu e a rua somaram 320 cubos filtrados. A atualização periódica da rua pode atrasar um quadro para evitar coincidir com a filtragem do céu.

### Apresentação com a primeira correção de sombras

Em Wayland, a janela contínua do Harbor deixa a fila de apresentação controlar a aquisição de imagens. O limite de 60 FPS espera após o desenho, antes da apresentação. O título do relógio em movimento passa a atualizar no máximo cinco vezes por segundo. O ciclo de luz continua a cada quadro. Use `-fps 0` para retirar o limite, `-vsync -fps 0` para seguir o monitor e `-swapchain-pacing=false` para restaurar a espera pelo compositor. Sem VSync pode ocorrer rasgo de imagem em superfícies que permitem apresentação imediata.

A [janela de 36 s da primeira correção](../../output/harbor/production/measurements/final-window.log) mediu 2.160 apresentações e **60,0 FPS** com VSync desligado e sem GI opcional. O intervalo mediano foi de 16,67 ms, o p95 de 16,74 ms e o p99 de 16,82 ms. Apenas o intervalo nº 3 passou de 25 ms, com 36,20 ms. Naquele quadro, 31,93 ms transcorreram até receber a imagem da superfície, incluindo a atualização e a simulação. Desenho e limitador somaram 4,16 ms. O retorno da apresentação e os eventos levaram 0,10 ms. Depois do primeiro segundo o máximo foi de 17,41 ms. Com o limite fixo, oscilações de centésimos de milissegundo contam como extrapolação de 16,67 ms. Por isso também registramos os percentis e os atrasos acima de 25 ms.

Houve variação entre execuções na mesma máquina. A [execução anterior](../../output/harbor/production/measurements/paced-window.log) atingiu 59,6 FPS, com p99 de 20,25 ms e 11 intervalos acima de 25 ms. Durante o desenvolvimento, outros ciclos com o mesmo limite chegaram a [58,0](../../output/harbor/production/measurements/production-60.log) e [60,0 FPS](../../output/harbor/production/measurements/steady.log). Outras renderizações e testes também estavam sendo executados no computador em parte do período. A variação não foi atribuída a uma única causa. A medição usa o início da atualização seguinte como limite superior para o instante de retorno da apresentação. A frequência de varredura real da tela não foi medida.

O [perfil de 48 quadros](../../output/harbor/production/measurements/production-profile.log) mediu 2,063 ms de CPU para simulação e montagem e 0,800 ms na codificação de sombras. Na GPU foram 4,529 ms em opacos, 1,945 ms nas sombras, 1,344 ms na oclusão ambiente e 1,325 ms no mapeamento de tons. As consultas de tempo foram síncronas, em execução separada.

### Desempenho sem janela com a primeira correção

A tabela usa a mesma compilação que a execução na janela acima. O dia inclui todas as fases do céu, da chuva e das luminárias. O jogo mantém o limite de 60 apenas na janela. A caminhada é um cenário separado de 720 intervalos.

| Cenário | FPS médio | p50 ms | p95 ms | p99 ms | Máximo ms | Acima de 16,67 ms |
|---|---:|---:|---:|---:|---:|---:|
| [Dia](../../output/harbor/production/measurements/paced-day.log) | 92,3 | 11,05 | 13,93 | 14,72 | 38,65 | 1 / 2.160 |
| [Dia com GI](../../output/harbor/production/measurements/paced-gi.log) | 79,7 | 12,59 | 15,25 | 16,97 | 44,32 | 27 / 2.160 |
| [Caminhada](../../output/harbor/production/measurements/paced-lane.log) | 95,8 | 10,79 | 12,13 | 12,75 | 23,76 | 1 / 720 |

O dia usou 3.566 instâncias no último enquadramento, 49 células, 320 cubos filtrados e 47.051 páginas de sombra reaproveitadas. A GI fica opcional porque seu p99 passou de 16,67 ms e as mudanças rápidas do céu excedem o orçamento das sondas. Houve execuções mais lentas com outros trabalhos simultâneos, incluindo [73,7 FPS no dia](../../output/harbor/production/measurements/production-day.log) e [63,2 FPS com GI](../../output/harbor/production/measurements/production-gi.log).

### Sombras da fachada na primeira correção

O padrão de pontos aparecia com a sombra do sol isolada. A busca de bloqueadores do filtro de sombras suaves (PCSS) comparava a profundidade central com amostras vizinhas mesmo em superfícies inclinadas. Uma parede podia contar como bloqueio de si mesma. A rotação do disco de doze amostras variava entre pixels e imprimia uma textura visível na penumbra.

No perfil de jogo, o shader projeta o plano da superfície no mapa da cascata. A busca e o filtro corrigem a profundidade de cada amostra com a inclinação local. Com histórico temporal, os pixels compartilham a rotação do disco em cada uma das oito fases. A oclusão ambiente usa interpolação bilinear e varia a direção com o deslocamento vertical da projeção. As cascatas se sobrepõem nas transições. A resolução de saída permanece em 1920 × 1080.

Em Vulkan, o teste do plano inclinado sem bloqueadores mediu erro máximo zero. Para a cena real, a cada pixel da parede (x de 1545 a 1599, y de 215 a 277), o teste subtrai a média dos quatro vizinhos imediatos. No quadro 40, a raiz da média dos quadrados desses resíduos de luminância caiu de **7,49 para 3,05** (59%). O desvio padrão da luminância na mesma região aumentou de 44,44 para 46,18. Essa medida local inclui a própria textura da parede. O controle `raw` troca o conjunto de filtros, incluindo a oclusão ambiente. A diferença total não pode ser atribuída a um único cálculo.

No [teste ampliado em Vulkan](../../output/harbor/production/measurements/vulkan-motion.log) descartei os primeiros 24 quadros e medi os 56 seguintes. A granulação espacial caiu de **7,51 para 3,20** (57%). A diferença absoluta média de luminância entre quadros aumentou de 0,349 para 0,655 na escala de 0 a 255. A alternativa com o disco fixo reduziu essa diferença para 0,222 e deixou mais grão, com resíduo espacial de 4,35. Girar o disco em um arco de 45° produziu valores de 0,642 e 3,55. Mantive a volta completa porque apresentou o menor resíduo espacial com variação média inferior a um nível por quadro. Veja os [dados das variantes](../../output/harbor/production/measurements/variations.log). A primeira versão do teste exigia redução espacial de pelo menos 25%, preservação de 90% do contraste e diferença média entre quadros de até 1,25.

```sh
GOD3_GFX_BACKEND=vulkan go run ./harbor -view cafe -hour 10 -dry -calm -frames 40 -shadow-view raw -out /tmp/cafe-raw.png
GOD3_GFX_BACKEND=vulkan go run ./harbor -view cafe -hour 10 -dry -calm -frames 40 -shadow-view all -out /tmp/cafe-all.png
GOD3_GFX_BACKEND=vulkan go test -p 1 ./render ./harbor/game -run '^Test(ObliqueReceiver|VulkanHarborShadowNoise)$' -count=1 -v
```

Para isolar as fontes, substitua `all` por `sun`, `sun-contact`, `local`, `ao` ou `none`. A luz continua acesa em todos os modos. Abra a [comparação interativa](../../output/harbor/production/comparar.html) para examinar a fachada e o letreiro com as capturas locais.

### Estabilidade atual das sombras em movimento

A rotação do disco podia favorecer um lado de uma folha estreita a cada quadro. Agora o primeiro conjunto de 12 amostras conduz duas decisões independentes nas sombras suaves do sol, no perfil de jogo com histórico temporal válido.

1. Se algumas amostras encontram bloqueadores e outras passam livres, a busca avalia também as posições opostas. A estimativa da profundidade média considera a quantidade de bloqueadores de cada lado.
2. Se a visibilidade filtrada estiver entre zero e um, o filtro combina os dois lados com pesos iguais. Regiões de visibilidade uniforme dispensam o segundo conjunto de leituras.

A reconstrução temporal também passa a descartar gradualmente o histórico quando um pixel parado cruza o limiar de mudança de cor. A decisão usa a intensidade da mudança e a fração dela que aparece na média da vizinhança. Mudanças fortes ou coerentes em toda a área ainda têm resposta imediata. O teste de borda emissiva verifica o quadro exato em que a luz muda.

O [vídeo comparativo](../../output/harbor/production/sombras.mp4) mostra a primeira correção à esquerda e a nova à direita. O detalhe superior está ampliado 3×. A linha inferior amplifica em 8× a diferença absoluta de luminosidade entre imagens consecutivas. Cada horário repete três vezes os mesmos 96 quadros a 60 Hz. O vídeo foi codificado depois das medições.

Na [comparação das duas versões](../../output/harbor/production/measurements/shadow/comparison.log), usei 120 quadros por câmera com `-dry -calm`, descartando os 24 iniciais. Calculei a luminância nos quadros originais, antes da compressão com perdas. A coluna de variação mede a média absoluta das diferenças entre quadros. Os saltos contam diferenças superiores a 8 níveis no mesmo pixel, como porcentagem de todas as comparações.

| Região e hora | Variação anterior → atual | Saltos anteriores → atuais | Grão RMS anterior → atual |
|---|---:|---:|---:|
| Sombra da palmeira, 10h | 0,656 → 0,283 | 0,717% → 0,003% | 3,200 → 2,962 |
| Sombra da palmeira, 15h | 1,111 → 0,336 | 2,609% → 0,029% | 2,310 → 2,467 |
| Padaria, 17h15 | 0,271 → 0,263 | 0,018% → 0,000% | 7,895 → 7,869 |
| Padaria, 20h | 0,322 → 0,296 | 0,063% → 0,022% | 8,853 → 8,713 |

Na parede, a variação caiu 57% de manhã e 70% à tarde. O grão espacial subiu cerca de 7% na amostra da tarde. Na região maior da fachada, a variação caiu de 0,660 para 0,400 às 10h e de 0,507 para 0,303 às 15h. Persistem alguns saltos, especialmente no letreiro à noite. A medida de grão inclui a textura da superfície.

O [teste em Vulkan](../../output/harbor/production/measurements/shadow/check-vk.log) usa 56 quadros após o aquecimento e exige variação média até 0,55 e no máximo 0,2% de saltos na sombra em ambos os horários. Mantém o teste de contraste e de grão em relação à referência às 10h. Os testes da Padaria verificam também o maior salto por pixel às 17h15.

#### Desempenho com as duas correções

Em Vulkan na RTX 3070 Ti, com 1920 × 1080, limite de 60 FPS, VSync desligado e sem a GI opcional, o mesmo executável passou por dois ciclos de 36 segundos em janela. A tabela mede os intervalos de apresentação desde a abertura da cena.

| Ciclo | FPS médio | p95 ms | p99 ms | Máximo ms | Acima de 25 ms |
|---|---:|---:|---:|---:|---:|
| [Primeiro](../../output/harbor/production/measurements/shadow/harbor-window.log) | 57,8 | 23,54 | 26,85 | 33,59 | 43 |
| [Repetição](../../output/harbor/production/measurements/shadow/repeat-window.log) | 60,0 | 16,74 | 16,83 | 17,57 | 0 |

Havia trabalho paralelo no projeto, incluindo a câmera automática e gravações do mercado. O executável atual inclui as mudanças de câmera e de abertura da janela. A [utilização da GPU antes da repetição](../../output/harbor/production/measurements/shadow/gpu-before.log) variou de 55% a 73%. Os testes não isolam o custo de cada mudança nem demonstram a causa da diferença de desempenho. Sem janela, o [dia](../../output/harbor/production/measurements/shadow/harbor-day.log) atingiu 75,9 FPS e a [caminhada](../../output/harbor/production/measurements/shadow/harbor-lane.log) atingiu 94,5 FPS. O [perfil separado](../../output/harbor/production/measurements/shadow/harbor-profile.log) inclui tempos de CPU e GPU.

### Estabilidade da placa Padaria

O suporte e as faces em `hangingSign` têm transformações fixas. Com câmera parada em 17h15, o deslocamento aparente das letras repetia o ciclo de oito amostras do TAA, inclusive sem chuva. A amostra atual ainda continha o deslocamento da projeção quando o shader comparava as cores com o histórico. Nas bordas, parte da diferença era interpretada como troca de iluminação.

A resolução nativa agora estima o centro do pixel com os nove valores já usados para medir a variação das cores. A interpolação quadrática tem limites locais. Um teste de vizinhança mantém o histórico em uma borda estável e permite apagar uma fonte luminosa sem deixar um rastro. A via de ampliação já entregava amostras centradas.

Na região das letras em 1080p (x de 1449 a 1547, y de 363 a 404), estimei a translação por mínimos quadrados sobre o gradiente da mediana temporal, incluindo ganho e deslocamento de luminância. Sem chuva, a amplitude estimada caiu de 0,55 × 0,54 px para 0,015 × 0,015 px. Com chuva, a medição inicial foi 0,54 × 0,53 px. A região maior com a moldura ainda tem alguma variação nas bordas. O teste permanente usa 24 quadros de aquecimento e 24 de observação. Ele verifica diferença média máxima entre quadros e contraste mínimo em níveis de luminância de 0 a 255. A primeira correção mediu 0,335 e 42,62. A versão atual mediu 0,312 e 42,61, com limites de 1,25 e 25. O maior salto individual foi de 4,06 níveis, abaixo do limite de 20.

```sh
GOD3_GFX_BACKEND=vulkan go test ./harbor/game -run TestVulkanPadariaStability -v -count=1
```

O [vídeo da Padaria](../../output/harbor/production/padaria.mp4) repete os 96 quadros medidos três vezes com ampliação de 4×. Na [medição](../../output/harbor/production/measurements/lettering.log) a região maior, incluindo a moldura, passou de 0,608 × 0,504 px a 0,065 × 0,140 px. O deslocamento estimado em uma imagem inclui mudanças na iluminação.

### Materiais, terreno e clima

- [Mapas e licenças](../game/art/scans/README.md) documentam as três superfícies. `surfaces.Import` aceita um sistema de arquivos, cor, normal, altura, rugosidade e metal opcional. A filtragem renormaliza as normais e incorpora a variância das inclinações à rugosidade. O importador do Studio exporta os três mapas de base e os metadados para o processo de compilação de texturas do projeto.
- `landform.Erode` redistribui material em inclinações altas, com bordas fixas. `landform.Scatter.Cell` usa altura, inclinação e uma semente persistente. O Harbor mantém uma região de 7 × 7 células de 16 m para vegetação baixa e pedras. A vegetação distante ainda usa recortes. Os prédios e as palmeiras principais ficam residentes.
- `render.NewAsyncCells` limita a concorrência dos geradores. Cancelar uma leitura impede que seu resultado afete um pedido posterior da mesma célula. Feche o fluxo e depois a fonte para aguardar os trabalhadores. Veja [streaming](../../render/docs/world-stream.md).
- A névoa e as nuvens usam o histórico da atmosfera. A exposição, a densidade, a sombra das nuvens e a intensidade das luminárias acompanham o horário. A reconstrução da imagem preserva a resolução do quadro e aplica a nitidez configurada pelo Harbor.
- `OceanFrame.Calm` vai de zero a um. A calmaria atenua as ondas curtas no deslocamento, nas normais e na reflexão. As ondas longas mantêm a fase e os rastros dependem da velocidade do casco. O barco amarrado continua oscilando. A reflexão planar usa as geometrias marcadas na cena.

## Física e uso no jogo

O [exemplo do cais](../../physics/example_dock_test.go) usa o plugin de física com um carrinho, uma carga e a água sob o cais. O corpo recebe a força dos pneus apenas quando há chão sob a suspensão. Um impacto acima do limite divide a caixa em três corpos e os flutuadores recebem força enquanto submersos. Execute o exemplo com `go test -v ./physics -run '^Example_dock$'`. As [instruções dos módulos](../../physics/README.md) descrevem as unidades e a ordem de integração.

No Harbor, o veleiro distante segue a direção do canal. A velocidade vem de `marine.Rig.Step`, com vento aparente, área da vela e resistência do casco a 120 Hz. O piloto continua responsável pelo rumo. A propulsão é uma aproximação aerodinâmica, sem integrar todas as forças da malha da vela. O barco atracado continua oscilando mesmo na calmaria. Cada casco acompanha a altura da malha deslocada em quatro pontos. A lavagem usa a distância ao casco e o rastro acompanha a popa.

As velas combinam pressão relativa, gravidade, vínculos de extensão, cisalhamento, flexão, amarras e colisão por cápsulas. O contato entre partículas atende malhas pequenas. Não há simulação geral de colisão entre todas as faces de tecido. Veículos e fratura ficam no módulo de física e no exemplo. A quebra atua em caixas centradas, ao longo de um eixo, e cria fragmentos físicos. A aplicação fornece os modelos visíveis. Não foram colocados veículos, obstáculos destrutíveis ou pessoas na rua do Harbor.

## Ferramentas do Studio

| Onde usar | Resultado |
|---|---|
| Project settings → Stage lighting → Outdoor lighting | Alterna entre o ajuste manual, céu encoberto, meio-dia, pôr do sol, hora azul e luz de lamparina. Os perfis de prévia preservam a câmera e as sombras do projeto. |
| Project settings → Camera & floor → Surface weather | Prévia da superfície em estado original, úmida, sob chuva ou coberta de neve. O ajuste afeta a prévia 3D, sem editar os componentes da cena. |
| Inspector → Terrain | Woodland e Open land mudam estradas, destinos e espaçamento de árvores em uma única operação de histórico. O controle manual de semente, tamanho dos blocos e distâncias continua disponível. |
| Mesh → Paint props | Define raio e tipo de pincel. Árvores exigem pelo menos 1,8 m entre candidatos da mesma pincelada e inclinação suave. Arbustos e grama admitem maior densidade. Ctrl+Z remove a pincelada inteira. |
| GPU effects → Particle motion | Ajusta duração, velocidade vertical, aceleração, trilha, colisão por profundidade e restituição no emissor. O efeito pode ser salvo e reaberto. |
| Viewport GPU passes | Mostra a soma dos intervalos medidos, a cobertura da medição, a etapa mais cara, a codificação de CPU, o reuso de sombras e as sondas pendentes. Sem timestamps, informa a indisponibilidade. A soma serve para diagnóstico, sem estimar frequência de apresentação. |

O comando abaixo gera uma biblioteca editável dentro de um projeto. Substitua a pasta de saída por uma pasta nova dentro de `assets`. A biblioteca contém três arquivos `.material`, nove PNGs e seus metadados. A publicação só acontece depois que todos os materiais e referências foram validados. Uma pasta já existente é preservada.

```sh
go run ./editor-src/cmd/finishes -scans harbor/game/art/scans -out /caminho/do/projeto/assets/harbor
```


## Verificação e arquivos locais

A partir da raiz do workspace, os comandos abaixo cobrem os módulos modificados. Para reduzir o tempo de validação, a execução final do pacote principal de renderização foi dividida em seis grupos disjuntos do mesmo binário de teste. Dos 490 casos de nível superior, 430 passaram e 60 foram ignorados pelas condições dos testes. Os outros 29 pacotes com testes passaram. A bateria separada de Vulkan executou 27 casos de nível superior na GPU. O teste ampliado de granulação e o teste da Padaria foram repetidos depois dela. Os testes de corrida foram direcionados aos novos módulos.

```sh
go test -timeout=12m ./gpu ./gogpu ./core/contracts/gfx ./physics/... ./editor-src/studio ./editor-src/cmd/finishes ./editor-src/project ./render/... ./harbor/... ./harbor/studio/...
go vet ./gpu ./gogpu ./core/contracts/gfx ./physics/... ./editor-src/studio ./editor-src/cmd/finishes ./editor-src/project ./render/... ./harbor/... ./harbor/studio/...
go test -race ./render ./render/landform ./render/surfaces ./physics/... -run 'Test(Async|OceanRow|OceanCalm|WindShadow|Scatter|Plant|Erosion|RigidPontoons|Vehicle|ImpactBreak|Cloth|SailPolar)' -count=1
GOD3_GFX_BACKEND=vulkan go test -p 1 ./render ./harbor/game ./editor-src/studio -run '^Test(ObliqueReceiver|Penumbra|AreaLightShadows|IndoorShadowContinuity|ShadowPresetSwitch|Temporal|Vulkan(Temporal|GIReceiver|Coast|MotionStream|GPUShadow|Shadow|VirtualShadow|OceanMirror|Padaria|HarborShadow|EffectsPanel))' -count=1 -v
```

Os [registros locais](../../output/harbor/production/measurements/) incluem [módulos](../../output/harbor/production/measurements/verified-suite.log), [Vulkan](../../output/harbor/production/measurements/complete-vk.log), seis arquivos `render-0.log` a `render-5.log` e [concorrência](../../output/harbor/production/measurements/race.log). A [baía](../../output/harbor/production/bay.mp4) tem 720 quadros e o [ciclo do dia](../../output/harbor/production/day.mp4) tem 2.160 quadros. Ambos foram gravados em 1080p a 60 quadros por segundo. Para executar a versão local compilada no Linux, use `GOD3_GFX_BACKEND=vulkan ./output/harbor/production/harbor -timelapse`.
