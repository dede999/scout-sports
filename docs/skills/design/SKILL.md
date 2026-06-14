# SKILL.md — Scout Design

Instruções para sessões de design do Scout.
Leia este arquivo inteiro antes de criar qualquer componente visual.

Este arquivo captura todas as decisões de design tomadas na sessão de concepção
do produto — paleta, identidade, componentes, comportamentos e referências.

---

## Identidade de marca

### Nome e símbolo

**Nome:** Scout

**Conceito:** radar esportivo — sempre monitorando, dados chegando antes de todo mundo.

**Símbolo (logo mark):**
- Fundo: quadrado arredondado `#0E1117`
- Elemento central: símbolo de radar com três círculos concêntricos em `#00C896`
- Círculo menor sólido no centro (ponto de origem)
- Linha de varredura saindo do centro em direção ao canto superior direito
- Arco de velocidade na parte inferior esquerda em `#00E8B0`
- Estética: minimalista, técnica, sem serifa

**Tagline:** *Dados ao vivo. Fantasy inteligente. Todos os esportes.*

### Filosofia visual — três pilares

| Pilar       | Descrição                                                                 |
|-------------|---------------------------------------------------------------------------|
| Radar       | Sempre monitorando. UI escura com dados vivos pulsando em verde-sinal.    |
| Velocidade  | Dados chegam antes de todo mundo. Latência baixa como identidade visual.  |
| Profundidade| Não só placar — contexto, história, projeções. Para o fã sério.           |

---

## Paleta de cores

Fonte da verdade em `packages/ui/tokens.css`. Nunca hardcodar hex em componentes.

### Cores principais

| Token CSS             | Hex       | Nome    | Papel semântico                                        |
|-----------------------|-----------|---------|--------------------------------------------------------|
| `--color-carbon`      | `#0E1117` | Carbon  | Background primário — tela base                        |
| `--color-ink`         | `#141B22` | Ink     | Cards, modais, drawers                                 |
| `--color-slate`       | `#1C2730` | Slate   | Inputs, hover states, bordas sutis                     |
| `--color-signal`      | `#00C896` | Signal  | **Ao vivo**, playoffs, confirmações, ações primárias   |
| `--color-live`        | `#00E8B0` | Live    | Dot pulsante ao vivo — variante mais clara do Signal   |
| `--color-alert`       | `#FF4D4D` | Alert   | Erro, rebaixamento, cartão vermelho, urgência          |
| `--color-gold`        | `#FACC15` | Gold    | Fantasy, odds, wild card, campeão, playoffs de destaque|
| `--color-frost`       | `#E8EAF0` | Frost   | Texto primário em dark mode                            |
| `--color-blue`        | `#378ADD` | Blue    | Time visitante nas stat bars, League Path UCL          |
| `--color-purple`      | `#C084FC` | Purple  | Afiliação, receita, badges de parceiro                 |
| `--color-orange`      | `#FF8A4C` | Orange  | Histórico de temporadas, séries de playoff             |

### Papéis semânticos por contexto

**Tabela de classificação — zonas:**
- Verde escuro `#00C896` → Playoff / Libertadores grupos
- Verde médio `#00C89670` → Libertadores pré / Wild Card
- Azul `#378ADD80` → Sul-Americana / Zona de acesso
- Vermelho `#FF4D4D` → Rebaixamento / Eliminação
- Amarelo `#FACC15` → Bye week garantido (NFL seed 1–2)

**Eventos de partida na timeline:**
- Amarelo `#FACC15` → Gol / Home run / Touchdown
- Vermelho `#FF4D4D` → Cartão vermelho / Expulsão
- Amarelo opaco `#FACC1570` → Cartão amarelo
- Cinza `rgba(255,255,255,0.3)` → Substituição / Evento neutro
- Verde `#00C896` → Início/fim de período, momento atual

**Stat bars (lado a lado):**
- Verde `#00C896` → time da casa (esquerda)
- Azul `#378ADD` → time visitante (direita)

**Timer do draft:**
- Verde `#00C896` → >20 segundos
- Amarelo `#FACC15` → ≤20 segundos
- Vermelho piscante `#FF4D4D` → ≤10 segundos (animation: blink)

---

## Tipografia

- **Font family:** `Inter` (fallback: `system-ui, sans-serif`)
- **Escala:**
  - 10px — labels, badges, timestamps secundários
  - 11px — texto de suporte, descrições, notas
  - 12px — texto corrido, listas, tabelas
  - 13px — texto primário de UI, nomes de times
  - 14px — títulos de seção, nomes de ligas
  - 16px — logo mark, títulos de página
  - 26–38px — placar ao vivo (font-weight: 500, letter-spacing: -0.02em)
- **Dados numéricos ao vivo:** sempre `font-weight: 500`, `letter-spacing: -0.02em`
- **Labels técnicos / código:** `font-family: monospace` (ex: tokens de stats como `xG`, `CF%`)

---

## Layout geral

### App mobile (scores.scout.app e fantasy.scout.app)

```
┌─────────────────────────┐
│  Topbar (56px)          │  Logo · Search · Bell · Avatar
├─────────────────────────┤
│  Sport tabs (40px)      │  Futebol · MLB · NHL · Tênis · F1 · +26
├─────────────────────────┤
│  Live banner (36px)     │  ● Ao vivo · 14 partidas agora
├─────────────────────────┤
│                         │
│  Section label          │  EM ANDAMENTO
│  Match card (colapsado) │
│  Match card (colapsado) │
│  Section label          │  ENCERRADAS
│  Match card (colapsado) │
│                         │
│  [scroll infinito]      │
│                         │
├─────────────────────────┤
│  Bottom nav (64px)      │  Início · Ao vivo · Fantasy · Histórico · Stats
└─────────────────────────┘
```

### Breakpoints
- Mobile: 390px (design principal)
- Tablet: 768px (layout de duas colunas para cards)
- Desktop: 1280px (sidebar de classificação + feed central)

### Espaçamento (baseado em 4px)
- `xs`: 4px
- `sm`: 8px
- `md`: 12px
- `lg`: 16px
- `xl`: 24px
- `2xl`: 32px

### Border radius
- Cards: 10px
- Badges / pills: 20px (totalmente arredondado)
- Inputs: 8px
- Avatars de manager: 50% (círculo)
- Crests de times: 5–9px (quadrado arredondado)

---

## Componentes — especificações detalhadas

### MatchCard — padrão colapsável (inspirado no MLB app)

**Estado colapsado** (default):
```
┌──────────────────────────────────────────┐
│ Champions League · Oitavas    [Ao vivo]  │  ← header 8px padding
├──────────────────────────────────────────┤
│  [RM]  Real Madrid    2 – 1  67'         │  ← grid 3 colunas: time | placar | tempo
│  [MC]  Man. City                         │
│                      ↓                  │  ← chevron centralizado
└──────────────────────────────────────────┘
```

**Estado expandido** (click/tap):
```
┌──────────────────────────────────────────┐
│ [header igual]                           │
├──────────────────────────────────────────┤
│  [RM]  Real Madrid    2 – 1  67'         │
│  [MC]  Man. City              ↑          │
├──────────────────────────────────────────┤
│ EVENTOS DA PARTIDA                       │
│  Vini Jr. 23' ⚽  |    | ⚽ Haaland 38' │  ← grid 3 col: home | linha | away
│  Bellingham 51' ⚽|    | 🟥 R.Dias 60'  │
├──────────────────────────────────────────┤
│ 58%  ████████░░  posse  ░░░░████  42%   │  ← stat bars simétricas
│  7   ███████░░   chutes ░░░░████   6    │
│ 1.8  ████████░   xG     ░░░░███   1.2  │
└──────────────────────────────────────────┘
```

**Comportamentos:**
- Animação: `max-height` transition de 0 para valor calculado, 300ms ease
- Estado preservado em memória de sessão (não reinicia ao scrollar)
- Borda muda de `rgba(255,255,255,0.07)` para `rgba(0,200,150,0.35)` quando aberto
- Card featured (partida em destaque): borda `#00C896` com background levemente verde

**Variante MLB:**
Estado colapsado mostra: times, placar, `"7ª entrada ▲"`, hits e erros.
Estado expandido mostra:
- Box score por inning (tabela: innings 1–9 com colunas vazias para futuras)
- Diamond de bases com corredores destacados em `#FACC15`
- Count: Balls · Strikes · Outs com dots coloridos
- Rebatedor atual e lançador atual

**Regra de atribuição de eventos:**
Eventos SEMPRE atribuídos ao time que os causou.
Grid de 3 colunas: `home_events | linha_central | away_events`.
Gols do time da casa ficam à esquerda. Gols do visitante à direita.
A linha central é uma borda vertical `rgba(255,255,255,0.07)` com dots entre eventos.

---

### MatchDetail — tela expandida de partida

**Hero:**
```
┌─────────────────────────────────────────┐
│  Champions League · Oitavas · Jogo 1    │
│                                         │
│  [RM]        2 – 1        [MC]         │
│  Real Madrid  67'  Man. City            │
│  V V E V V   HT 1–1  V D V V E         │  ← forma dos últimos 5
│                                         │
│  ● Ao vivo · Árbitro: C. Turpin · Bernabéu │
└─────────────────────────────────────────┘
```

**Tabs:** Stats | Timeline | Escalação | H2H

**Tab Stats:**
- Stat bars simétricas por categoria
- Home à esquerda (verde), visitante à direita (azul)
- Valor numérico em cada extremidade
- Label da categoria centralizado entre as barras
- Categorias: Posse · Chutes · No gol · xG · Passes · % Passes · Faltas · Cartões · Escanteios

**Tab Timeline:**
- Linha vertical central com dots de eventos
- Eventos à esquerda para home, direita para away
- Ícones: ⚽ gol (gold) · 🟥 vermelho (alert) · 🟨 amarelo (gold opaco) · ↕ substituição (cinza)
- Assistências como subtexto abaixo do nome do marcador
- Ponto verde pulsante marca o minuto atual ao vivo
- Eventos de início/fim de período: ícone de apito, centralizado

**Tab Escalação:**
- Grid 2 colunas: home à esquerda, away à direita
- Away espelhado (flex-direction: row-reverse)
- Ícones de eventos ao lado do nome (gol, cartão)
- Cabeçalho com formação tática (4-3-3, 4-2-3-1…)

**Tab H2H:**
- Resumo: vitórias home | empates | vitórias away (3 boxes coloridos)
- Lista de confrontos históricos: data · competição · placar · resultado (badge V/E/D)

---

### StandingsTable — classificação com zonas

**Estrutura por liga:**

Brasileirão (flat, 20 times):
```
# | TIME           | MP  W  D  L | GF GA GD | PTS | FORMA
──┼────────────────┼─────────────┼──────────┼─────┼──────────
1 | ● Flamengo     | 38 26  8  4 |  82 41 41|  86 | V V E V V
  │ (verde escuro — Libertadores grupos)
5 | ● Palmeiras    | 38 24  8  6 |  75 38 37|  80 | V V V E D
  │ (verde médio — Libertadores pré)
7 | ● Grêmio       | ...                                      
  │ (azul — Sul-Americana)
17| ● Criciúma     | ...
  │ (vermelho — Rebaixamento)
```

NHL (por divisão, por conferência):
```
CONFERÊNCIA LESTE
  DIVISÃO ATLANTIC
  SEED | TIME          | GP  W OTW OTL  L | PTS | FORMA   | CLINCH
  ─────┼───────────────┼──────────────────┼─────┼─────────┼───────
    1  | ● Boston      | 82 49  7   6  20 | 111 | V V E V V| [P]
    2  | ● Toronto     | ...
    3  | ● Florida     | ...
  ─────────────────────── Wild Card ──────────────────────────────
  WC1  | ● Detroit     | ...
  WC2  | ● Ottawa      | ...
```

**Badges de clinch:**
- `[P]` Campeão do President's Trophy (ouro)
- `[Z]` Campeão de conferência (verde)
- `[X]` Classificado para playoffs (verde)
- `[Y]` Campeão de divisão (verde mais escuro)
- `[*]` Bye week garantido (amarelo — NFL)
- `[E]` Eliminado (vermelho opaco)

---

### OddsWidget — integração de afiliação

**Layout na tela de partida:**
```
┌─────────────────────────────────────────┐
│  ODDS AO VIVO              ● Betano     │
├──────────────┬──────────┬───────────────┤
│  Flamengo    │  Empate  │   Botafogo    │
│    1.08 ▼    │  8.50 ▲  │   21.00 ▲    │  ← odds piscam ao mudar
│  antes 1.45  │ antes 3.8│  antes 7.20  │
└──────────────┴──────────┴───────────────┘
│  Seleção: Flamengo vence  Odd: 1.08    │
│  Retorno: R$10.80 por R$10             │
│  [──────── Apostar na Betano ↗ ────────]│  ← botão amarelo gold
│  Aposte com responsabilidade · +18     │
└─────────────────────────────────────────┘
```

**Comportamento das odds:**
- Quando odd sobe: pisca verde (`#00C896`) por 500ms
- Quando odd desce: pisca vermelho (`#FF4D4D`) por 500ms
- Variação anterior sempre exibida abaixo
- Odd selecionada: card com borda gold e background levemente amarelo

**Mercados adicionais** (abaixo das odds principais):
- Lista de market items: label + odd pill clicável
- Pills selecionadas: borda gold + background gold opaco
- Categorias: Próximo gol · Total de gols · Escanteios · Cartões · Player props

**Disclaimer obrigatório** (sempre visível, nunca omitir):
`Conteúdo patrocinado · Aposte com responsabilidade · +18 · Parceiro regulamentado pela SPA/MF`

---

### DraftRoom — sala de draft ao vivo (fantasy.scout.app)

**Layout:**
```
┌─────────────────────────────────────────┐
│ ← Sala de Draft    [liga] [AO VIVO] ●  │
├─────────────────────────────────────────┤
│ Escolhendo agora: [Você]               │
│ Rodada 2 · Pick 5 de 8   [████░░] 36s  │  ← timer com barra
├─────────────────────────────────────────┤
│ [MF✓][LG✓][RB✓][VC→][JP][CS][FN][AN] │  ← fila de managers
├─────────────────────────────────────────┤
│ Jogadores | Meu Time | Feed             │  ← tabs
├─────────────────────────────────────────┤
│ 🔍 Buscar jogador...                    │
│ [Todos][SP][RP][C][1B][2B][3B][SS][OF] │
│                                         │
│ 1  [NYY] Aaron Judge     OF  42.1 [Escolher]│
│ 2  [LAD] Shohei Ohtani   SP  40.8 ✓ escolhido│
│ 3  [ATL] Ronald Acuña    OF  38.5 ✓ escolhido│
└─────────────────────────────────────────┘
│ [🔍]  [──── Escolher automaticamente ────]│
└─────────────────────────────────────────┘
```

**Identidade do fantasy team (aba Meu Time):**
```
┌─────────────────────────────────────────┐
│ [Crest]  Corsairs FC          8/23     │
│          André · Manager               │
│          Clássicos da Firma            │
│                                         │
│ ● ● ● ● ● ● ● ●  ← seletor de cores   │
└─────────────────────────────────────────┘
```

**Seletor de cores do fantasy team:**
- 8 swatches de cores predefinidas
- Cor selecionada: borda com a cor secundária do par
- Mudança reflete imediatamente no crest e na fila de managers
- Persiste via PATCH /fantasy/teams/:id

**Crest do team:**
- Fundo: `colors.primary` escolhido pelo manager
- Iniciais: `colors.secondary` — primeiras letras do nome do time
- Border radius: 12px
- Tamanho: 48px na aba Meu Time, 34px na fila de managers

**Crests de times reais (jogadores):**
- Fundo: `teams.colors.primary` (do banco)
- Texto: `teams.colors.secondary` (sigla do time)
- Tamanho: 22px nos slots do roster, 32px na lista de jogadores

---

### TeamHistoryPage — página histórica estilo Hockey Reference

**Hero do time:**
```
[Logo grande]  Boston Bruins
               101 temporadas na NHL (1924–25 a 2025–26)
               6 Stanley Cups · 78 aparições no playoff
               Record histórico: 3482-2527-791-236
```

**Bar chart de resultados da temporada:**
- Barras verticais por jogo, agrupadas por mês
- Verde para vitória (altura = margem)
- Vermelho para derrota (abaixo da linha zero)
- Hover: detalhes do jogo em tooltip
- Click: abre tela expandida da partida

**Tabela de temporadas (N Seasons):**
```
Temporada | Liga | GP  W  L  OL | PTS | PTS%  | SRS   | SOS  | Finish      | Playoffs          | Treinador
──────────┼──────┼──────────────┼─────┼───────┼───────┼──────┼─────────────┼───────────────────┼──────────
2025–26   | NHL  | 82 45 27  10 | 100 | .610  | 0.31  | 0.04 | 4th of 8   | Lost R1 (4-2) BUF | M. Sturm
2024–25   | NHL  | 82 33 39  10 |  76 | .463  | -0.57 | 0.04 | 8th of 8   | —                 | J. Montgomery
```

- Temporadas com playoff: asterisco (*) no nome do time
- `Finish` e `Playoffs` são linkáveis para a série correspondente
- Ordenação padrão: mais recente primeiro

---

## Referências visuais

### Anti-referência (o que evitar)

**FlashScore / SofaScore:**
- Tabelas de classificação sem zonas coloridas com semântica real
- Eventos de partida sem atribuição clara de time
- UI densa sem hierarquia de informação
- Sem diferenciação de produtos — tudo parece igual

**Sports Reference (hockey-reference.com, baseball-reference.com):**
- Dados excelentes, UI anos 90
- Sem mobile-first
- Sem dados ao vivo
- Sem fantasy integrado
- Sem localização para BR

### Referências positivas

**MLB app:**
- Cards compactos com expansão inline
- Box score por inning como elemento central
- Diamond de bases como visualização elegante

**Hockey Reference:**
- Profundidade histórica de dados por time e por temporada
- Bar chart de resultados da temporada
- Tabela de N seasons como página canônica do time

**TheScore:**
- Dark mode consistente
- Integração de odds contextual não intrusiva
- Navegação bottom tab mobile-first

---

## Padrões de animação

| Elemento              | Animação                             | Duração  |
|-----------------------|--------------------------------------|----------|
| Card expandindo       | `max-height` 0 → auto                | 300ms ease|
| Odd mudando           | Flash de cor (verde↑ ou vermelho↓)   | 500ms    |
| Dot ao vivo           | `opacity` 1 → 0.3 → 1 (pulse)       | 1400ms infinite |
| Timer urgente (<10s)  | `opacity` 1 → 0.5 → 1 (blink)       | 800ms infinite |
| Chevron rotacionando  | `transform: rotate(180deg)`          | 250ms    |
| Pick no draft         | Slide + fade para roster             | 400ms    |
| Clinch badge          | Scale 0 → 1 (pop)                    | 200ms    |

---

## Ads — posicionamento e restrições

**Onde podem aparecer (usuários free):**
- Entre cards de partidas na lista principal (a cada 5–6 cards)
- Sidebar direita no layout desktop (300×250 ou 300×600)
- Banner inferior fixo no mobile (320×50) — apenas quando não há bottom nav visível

**Onde NUNCA aparecem:**
- Tela expandida de partida ao vivo (durante o jogo)
- Sala de draft (durante o draft ativo)
- Dentro de qualquer modal ou overlay
- Para usuários `subscription_tier: pro`

**Formato preferido:**
- Google AdSense no início (fácil de implementar)
- Display ads nativos que seguem a paleta escura quando possível
- Nunca ads autoplaying com som

---

## Animações de celebração — Score Events

Quando um evento de pontuação ocorre ao vivo, uma animação de celebração é exibida
sobre o card da partida ou na tela expandida. É um diferencial visual real — nenhum
concorrente faz isso com esta qualidade.

### Cores da animação — baseadas no time que marcou

A animação NÃO usa cores fixas da paleta Scout. Usa as cores do time que causou o evento,
lidas de `teams.colors` no banco.

- **Cor primária da animação** → `teams.colors.primary` do time que marcou
- **Cor secundária / brilho / partículas** → `teams.colors.secondary`
- **Fallback** (sem `team_id` no evento) → Gold `#FACC15` para intensidade máxima, Signal `#00C896` para alta

**Edge case — times com cor primária escura:**
Times como Botafogo (preto `#000000`) ou times com cores muito próximas ao background
`#0E1117` ficariam invisíveis. Regra:

```ts
function getCelebrationColors(team: Team): { primary: string; secondary: string } {
  const luminance = getLuminance(team.colors.primary)
  // Se luminância < 0.08 (muito escuro), inverter dominância
  if (luminance < 0.08) {
    return {
      primary: team.colors.secondary,   // cor clara vira dominante
      secondary: team.colors.primary,   // cor escura vira acento
    }
  }
  return team.colors
}
```

### Três níveis de intensidade

| Nível    | Estilo                                              | Quando usar                                    |
|----------|-----------------------------------------------------|------------------------------------------------|
| Máxima   | Texto grande pulsante + burst de partículas radiais | GOL, HOME RUN, GRAND SLAM, SIX, HAT TRICK     |
| Alta     | Texto grande, sem partículas                        | FOUR, WICKET, TOUCHDOWN, SET, STRIKE OUT       |
| Média    | Texto menor, flash sutil na borda do card           | RUN, CARTÃO VERMELHO, PENALTY, YELLOW          |

### Configuração por esporte — `sport_stat_schemas.celebration_events`

Cada esporte define seus próprios gatilhos no banco. O frontend lê isso — sem
`if/else` por esporte no código de componentes.

```json
{
  "sport": "football",
  "celebration_events": {
    "goal": {
      "intensity": "max",
      "labels": {
        "pt-BR": "GOL!",
        "en-US": "GOAL!",
        "es":    "¡GOL!"
      }
    },
    "own_goal": {
      "intensity": "max",
      "labels": {
        "pt-BR": "GOL CONTRA",
        "en-US": "OWN GOAL",
        "es":    "AUTOGOL"
      }
    },
    "penalty_goal": {
      "intensity": "max",
      "labels": {
        "pt-BR": "PÊNALTI!",
        "en-US": "PENALTY!",
        "es":    "¡PENAL!"
      }
    },
    "red_card": {
      "intensity": "medium",
      "labels": {
        "pt-BR": "EXPULSO",
        "en-US": "RED CARD",
        "es":    "EXPULSADO"
      }
    }
  }
}
```

```json
{
  "sport": "baseball",
  "celebration_events": {
    "homerun": {
      "intensity": "max",
      "labels": {
        "pt-BR": "HOME RUN!",
        "en-US": "HOME RUN!",
        "es":    "¡JONRÓN!"
      }
    },
    "grand_slam": {
      "intensity": "max",
      "labels": {
        "pt-BR": "GRAND SLAM!",
        "en-US": "GRAND SLAM!",
        "es":    "¡GRAND SLAM!"
      }
    },
    "run_scored": {
      "intensity": "medium",
      "labels": {
        "pt-BR": "CORRIDA",
        "en-US": "RUN",
        "es":    "CARRERA"
      }
    },
    "strikeout": {
      "intensity": "high",
      "labels": {
        "pt-BR": "STRIKE OUT!",
        "en-US": "STRIKE OUT!",
        "es":    "¡PONCHE!"
      }
    }
  }
}
```

```json
{
  "sport": "hockey",
  "celebration_events": {
    "goal": {
      "intensity": "max",
      "labels": {
        "pt-BR": "GOL!",
        "en-US": "GOAL!",
        "es":    "¡GOL!"
      }
    },
    "hat_trick": {
      "intensity": "max",
      "labels": {
        "pt-BR": "HAT TRICK!",
        "en-US": "HAT TRICK!",
        "es":    "¡HAT TRICK!"
      }
    },
    "penalty_shot_goal": {
      "intensity": "max",
      "labels": {
        "pt-BR": "SHOOTOUT!",
        "en-US": "SHOOTOUT GOAL!",
        "es":    "¡PENALTI!"
      }
    }
  }
}
```

```json
{
  "sport": "cricket",
  "celebration_events": {
    "six": {
      "intensity": "max",
      "labels": {
        "pt-BR": "SIX!",
        "en-US": "SIX!",
        "es":    "¡SEIS!"
      }
    },
    "four": {
      "intensity": "high",
      "labels": {
        "pt-BR": "FOUR!",
        "en-US": "FOUR!",
        "es":    "¡CUATRO!"
      }
    },
    "wicket": {
      "intensity": "high",
      "labels": {
        "pt-BR": "WICKET!",
        "en-US": "WICKET!",
        "es":    "¡WICKET!"
      }
    },
    "run": {
      "intensity": "medium",
      "labels": {
        "pt-BR": "RUN",
        "en-US": "RUN",
        "es":    "CARRERA"
      }
    }
  }
}
```

### Especificação técnica da animação

**Intensidade máxima — burst + texto pulsante:**

```
Fase 1 (0–200ms):   Texto entra de scale(0.5) → scale(1.15), opacity 0 → 1
Fase 2 (200–400ms): Texto pulsa scale(1.15) → scale(1.0), partículas explodem radialmente
Fase 3 (400–1800ms):Texto permanece, partículas desaparecem com fade
Fase 4 (1800–2200ms):Tudo faz fade out — opacity 1 → 0
Total: ~2200ms
```

**Partículas (burst radial):**
- 12–16 partículas em direções aleatórias
- Cor: `team.colors.secondary` com `opacity: 0.8`
- Forma: pequenos círculos (4–8px) e linhas curtas
- Distância máxima do centro: 80–120px
- Cada partícula com timing ligeiramente diferente (stagger 20–50ms)

**Intensidade alta — texto grande sem partículas:**
```
Fase 1 (0–150ms):   Scale(0.8) → scale(1.0), opacity 0 → 1
Fase 2 (150–1400ms):Texto permanece estático
Fase 3 (1400–1800ms):Fade out
Total: ~1800ms
```

**Intensidade média — flash na borda do card:**
```
Fase 1 (0–100ms):   Borda do card flash para team.colors.primary
Fase 2 (100–500ms): Texto pequeno aparece no canto superior direito do card
Fase 3 (500–1200ms):Fade out simultâneo de borda e texto
Total: ~1200ms
```

**Posicionamento:**
- Na lista de cards: overlay sobre o card específico da partida, centralizado
- Na tela expandida: overlay full-width abaixo do hero score
- Z-index: acima de tudo exceto modais

**Localização:**
- Locale lido de `user.country_code` → mapeia para locale string
- Fallback: `en-US` para usuários não autenticados
- Mapeamento: `BRA` → `pt-BR`, `USA/CAN` → `en-US`, países hispânicos → `es`

**`prefers-reduced-motion`:**
```css
@media (prefers-reduced-motion: reduce) {
  /* Sem partículas, sem scale — apenas fade do texto */
  .celebration-burst { display: none; }
  .celebration-text  { animation: fadeInOut 1500ms ease; }
}
```

### Exemplo de uso no componente

```tsx
// O componente lê a config do banco — nunca tem lógica de esporte hardcoded
<CelebrationOverlay
  event={matchEvent}           // { type: "goal", team_id: "..." }
  teamColors={team.colors}     // { primary: "#CC0000", secondary: "#FFFFFF" }
  celebrationConfig={          // lido de sport_stat_schemas
    sportStatSchema.celebration_events[matchEvent.type]
  }
  locale={user?.country_code ?? "en-US"}
/>
```

---

## Filosofia de espaço — princípios de preenchimento

Espaço vazio em uma plataforma de dados esportivos é desperdício de contexto, não respiro elegante. Cada cm² deve responder: *"o que o usuário quer saber a seguir?"*

### Três tipos de espaço no Scout

| Tipo | Onde aparece | O que vai lá |
|------|-------------|--------------|
| **Espaço contextual** | Ao lado de dados principais | Dado relacionado que aprofunda — não decora |
| **Espaço de navegação** | Entre seções | Atalho inteligente para o próximo passo natural |
| **Espaço de espera** | Coluna vazia, empty state | Skeleton loader ou empty state com ação clara |

### Regra de ouro
> Pergunte: *"se o usuário está olhando X, qual é a próxima coisa que ele quer saber?"* Coloque isso no espaço vazio. Se não há resposta óbvia, use um skeleton até ter dados.

---

## Preenchimento de espaço por página

### Página de competição (`/competitions/[slug]/[season]`)

**Coluna direita — quando não há eventos (sem artilheiros/disciplinar):**
```
┌──────────────────────────────────┐
│  PRÓXIMAS PARTIDAS               │  ← lista de até 5 jogos futuros desta comp
│  Dom 15/06  Flamengo × Botafogo  │
│  Dom 15/06  Santos × Corinthians │
│  ...                             │
├──────────────────────────────────┤
│  MELHOR ATAQUE    Athletico-PR   │  ← stat highlights da temporada
│  65 gols marcados                │
│  MELHOR DEFESA    Corinthians    │
│  22 gols sofridos                │
└──────────────────────────────────┘
```

**Quando há classificação mas a temporada está em andamento — abaixo da tabela:**
```
┌──────────────────────────────────┐
│  ÚLTIMOS RESULTADOS  Rodada 12   │  ← mini feed da última rodada, 3 cols
│  FLA 2–0 BOT  COR 1–1 PAL       │
│  GRE 3–1 INT  SAO 0–2 ATL       │
└──────────────────────────────────┘
```

---

### Página de time (`/teams/[id]`)

**Acima da tabela de temporadas — banner de identidade:**
```
┌────────────────────────────────────────────────────┐
│  ●  CRUZEIRO   ←── cor primária do time como accent│
│                                                    │
│  3 títulos Brasileirão  ·  14 temporadas na base   │
│  Melhor: 76 pts (2013)  ·  Última vez top-4: 2018  │
└────────────────────────────────────────────────────┘
```
Dados derivados de `team_season_stats` — nenhuma hardcode.

**Ao lado da tabela de temporadas (desktop, col ~220px):**
```
┌─────────────────────┐
│  FORMA RECENTE      │
│  ██░░██  ← sparkline│  últimas 8 temporadas em pontos
│  (links p/ cada ano)│
├─────────────────────┤
│  MÉDIAS HISTÓRICAS  │
│  56.2 pts / temporada│
│  1.34 gols / jogo   │
└─────────────────────┘
```

---

### Home page (`/`)

**Acima dos grupos de competição — quando há jogo ao vivo:**
```
┌────────────────────────────────────────────────────┐
│  ● AO VIVO AGORA                      14 partidas │
│  ──────────────────────────────────────────────── │
│  Flamengo  2–1  Botafogo   73'  Brasileirão R18   │  ← featured match
│  [Ver partida completa →]                          │
└────────────────────────────────────────────────────┘
```

**Quando não há jogos ao vivo — entre grupos:**
```
┌────────────────────────────────────────────────────┐
│  PRÓXIMO JOGO  Hoje 21h                            │
│  Flamengo ×  Botafogo  · Brasileirão · Rodada 18  │
└────────────────────────────────────────────────────┘
```

---

## Padrões de layout modernos

### Bento Grid

Inspirado por Linear, Apple e dashboards modernos. Blocos de tamanhos variados que compõem uma grade harmônica. No Scout, aplica-se principalmente ao desktop da página de time e da página de competição.

**Regras:**
- Grid base: 12 colunas, gap 16px
- Cells: sempre múltiplos de 3 ou 4 colunas
- Mobile: sempre uma coluna (sem bento — linear)
- Nunca misturar células de heights muito diferentes na mesma linha

**Exemplo — competition page desktop:**
```
┌──────────────────────────────┬──────────────┐
│                              │  Artilheiros │  8 cols | 4 cols
│    Standings (8 cols)        │              │
│                              ├──────────────┤
│                              │  Disciplinar │
└──────────────────────────────┴──────────────┘
```

**Exemplo — team page desktop:**
```
┌──────────────────────┬───────────┬───────────┐
│  Identity Banner     (12 cols)               │
├──────────────────────┼───────────┴───────────┤
│                      │  Medias históricas    │
│  Tabela (8 cols)     │  (4 cols)             │
│                      ├───────────────────────┤
│                      │  Sparkline de pontos  │
└──────────────────────┴───────────────────────┘
```

---

### Ambient Identity (identidade ambiente)

Quando o usuário está no contexto de um time específico, a identidade visual do time permeia sutilmente o fundo. Inspirado no Spotify (páginas de artista), Linear (workspace accent color) e nos apps da NBA/NFL.

**Implementação:**
```css
/* Gradient radial no topo da página do time, usando cor primária do time */
.team-hero {
  background: radial-gradient(
    ellipse 80% 300px at 50% -60px,
    color-mix(in srgb, var(--team-primary) 18%, transparent),
    transparent
  );
}
```

**Regras:**
- Opacidade máxima: 20% da cor primária do time
- Nunca comprometer a legibilidade do texto (`--color-frost` sobre o gradient)
- Só aplica-se ao hero/banner — nunca à tabela de dados
- Verifica luminância: times com cor muito escura (#000000, #111...) usam a cor secundária

---

### Data Hero Stats

Componente de "stat em destaque" — número grande com contexto. Usar em summaries de time e highlights de competição.

```
┌─────────────────┐
│      76         │  ← font-size: 38px, font-weight: 500, letter-spacing: -0.03em
│   PONTOS        │  ← 10px, uppercase, letter-spacing: 0.1em, frost/40
│   em 2013       │  ← 11px, frost/30
└─────────────────┘
```

**Variante com delta (comparação ano anterior):**
```
│      76    +12  │  ← delta em signal (positivo) ou alert (negativo), 14px
```

**Grade de 3 stats por linha — breakpoint sm+:**
```
┌─────────┬─────────┬─────────┐
│   76    │   23    │    7    │
│  PONTOS │ VITÓRIAS│ EMPATES │
└─────────┴─────────┴─────────┘
```

---

### Skeleton Loaders

Nunca spinner. Skeleton sempre. Mostra a forma do conteúdo que vai chegar — reduz percepção de latência.

**Regras:**
- Cor base: `#1C2730` (Slate)
- Shimmer: `background: linear-gradient(90deg, Slate 0%, #253040 50%, Slate 100%)` animando `background-position`
- Duration: 1.5s infinite
- Nunca mostrar skeleton por mais de 3s — após isso, mostrar empty state

**Componentes que precisam de skeleton:**
- `StandingsTable` — simular linhas da tabela (20 rows, altura 40px each)
- `ScorerRow` — simular 10 linhas com dot + nome + número
- `TeamIdentityBanner` — simular o bloco de stats

**Implementação base (Tailwind):**
```tsx
function SkeletonRow({ cols = 6 }: { cols?: number }) {
  return (
    <tr className="border-b border-white/5">
      {Array.from({ length: cols }).map((_, i) => (
        <td key={i} className="px-2 py-3">
          <div className="h-3 rounded bg-slate animate-pulse" style={{ width: `${60 + Math.random() * 30}%` }} />
        </td>
      ))}
    </tr>
  );
}
```

---

### Empty States

Não é "Nenhum dado disponível". É uma oportunidade de navegação.

**Estrutura:**
```
[ícone sutil — 32px, frost/15]
Texto primário — frost/40, 14px
Texto de ação — frost/25, 12px, com link ou CTA

Ex: "Classificação não calculada para esta temporada."
    "Execute --mode=standings para gerar."   ← para ambiente dev
    "Dados ainda não disponíveis."            ← para usuário final
```

**Regras:**
- Ícone: sempre `frost/15` (não colorido, não chama atenção desnecessária)
- Texto primário: `frost/40`
- CTA/link: `signal` ou `frost/60` com `hover:text-signal`
- Padding vertical mínimo: `py-12`
- Nunca usar "Ops!", "Uh oh" ou linguagem de erro quando não é um erro

---

### Form Trend Indicator (sparkline de pontos)

Mini-gráfico de barras inline para mostrar evolução ao longo do tempo. Implementado com SVG inline — sem biblioteca de charts.

```tsx
function PointsSparkline({ values }: { values: number[] }) {
  const max = Math.max(...values);
  const W = 80, H = 24, gap = 2;
  const bw = (W - gap * (values.length - 1)) / values.length;
  return (
    <svg width={W} height={H} className="overflow-visible">
      {values.map((v, i) => {
        const h = (v / max) * H;
        const x = i * (bw + gap);
        return <rect key={i} x={x} y={H - h} width={bw} height={h}
                     rx={1} fill={i === values.length - 1 ? "#00C896" : "#1C2730"} />;
      })}
    </svg>
  );
}
```

---

## Tendências 2025–2026 aplicadas ao Scout

Curado de Dribbble, Awwwards, Linear blog, Apple HIG, e apps de referência (Sofascore, OneFootball, ESPN, NBA App).

| Tendência | Como aplica ao Scout | Onde implementar |
|-----------|---------------------|-----------------|
| **Bento Grid** | Layout de páginas de time e competição no desktop | TeamPage, CompetitionPage |
| **Ambient Identity** | Cor do time no fundo da TeamPage (gradient radial sutil) | TeamPage hero |
| **Data Hero Stats** | Números grandes com contexto na summary do time | TeamPage banner, CompetitionPage highlights |
| **Skeleton Loaders** | Substituir todos os estados de loading por skeletons | Todos os componentes de dados |
| **Sticky contextual header** | Ao scrollar a tabela, o header fica visível com o nome da competição | StandingsTable |
| **Micro-interaction em hover** | Linha da tabela: background sutil + indicador de link no nome do time | StandingsTable, TeamHistory |
| **Inline stat bars** | Na página de time, barra de % vitórias/empates/derrotas ao lado dos números | TeamPage |
| **Progressive disclosure** | Na home, match card expande inline sem navegar; na competition, top scorers colapsáveis | MatchCard, CompetitionPage |
| **Semantic color at scale** | Cores de zona da tabela com gradiente de intensidade (mais saturado = mais relevante) | StandingsTable zones |
| **Números com magnitude** | Sparkline de pontos por temporada na página do time | TeamPage sidebar |

### O que NÃO importar das tendências
- **Glassmorphism pesado**: backdrop-filter blur em componentes de dados prejudica legibilidade. Usar apenas em overlays/modais.
- **Gradientes de aurora**: bonito em landing pages, ilegível em tabelas. Apenas no hero da TeamPage.
- **Fontes display (ex: Syne, Clash Display)**: Inter já é a escolha certa para dados densos. Não trocar.
- **Modo claro**: Scout é dark-first por filosofia de produto. Não adicionar light mode antes do MVP validado.
- **Micro-animações em dados ao vivo**: animar números que mudam frequentemente cansa o olho. Só piscar uma vez na mudança.

---

## Guia de preenchimento por situação

### "Tenho dados, mas a página parece esparsa"
1. Adicionar Data Hero Stats com os 3 números mais relevantes do contexto
2. Verificar se há um Bento Grid possível (dividir coluna única em 2 colunas no desktop)
3. Adicionar Form Trend Indicator se há série temporal disponível

### "Não tenho dados ainda"
1. Skeleton Loader — nunca tela em branco
2. Empty state com texto específico e ação possível
3. Se dados existem mas estão em outra página, adicionar link contextual

### "Tenho uma coluna vazia à direita"
1. Verificar o que o usuário provavelmente quer saber a seguir (contexto)
2. Candidatos ordenados: próximas partidas > destaques da rodada > stats da temporada > H2H mais comum
3. Se nenhum cabe, reduzir a coluna para zero e expandir o conteúdo principal

### "O scroll é longo demais sem pontos de referência"
1. Adicionar section headers com sticky position e fundo levemente opaco
2. Quebrar em tabs quando há mais de 3 categorias de informação distintas
3. Sticky summary no topo da tabela ao scrollar (nome da competição + rodada atual)

---

## Referências de UX — concorrentes

Sites de esporte com mais tráfego e o que fazem bem (e o que evitar):

| Site | ~Visitas/mês | Ponto forte principal |
|---|---|---|
| FlashScore | 150M | Densidade de informação, favoritos, push notifications |
| SofaScore | 70M | Ratings de jogadores, heatmaps, xG, design limpo |
| FotMob | 30M | Mobile-first, momentum chart, UX mais enxuta |
| WhoScored | 15M | Ratings algorítmicos, formações, stats por partida |

### O que vale implementar no Scout

| Padrão | Descrição | Prioridade |
|---|---|---|
| **Sticky competition header** | Header da competição fica fixo ao scrollar lista de partidas | Alta |
| **Form dot com tooltip** | Hover no dot de forma mostra "V 2-0 Flamengo, 14 abr" | Alta |
| **Próximo jogo no card de time** | Na página de time, bloco de "Próxima partida" sempre visível | Alta |
| **Match momentum graph** | Gráfico de domínio ao longo dos 90min (pressão, posse, chutes) | Média |
| **Player rating per match** | Nota 1–10 por jogador calculada de stats de match_events | Média |
| **Favoritos com live badge** | Competições/times favoritados pulsam quando há jogo ao vivo | Média |
| **H2H rápido no card** | Ao expandir partida, mini-histórico de confrontos diretos | Baixa |

### O que NÃO copiar dos concorrentes

- Anúncios interstitial (FlashScore) — destroem o fluxo
- Odds em todo lugar da tela — Scout faz contextual na partida, não em listas
- Scroll infinito vertical sem agrupamento por data/competição
- Login obrigatório para ver qualquer dado histórico

### Regra de espaço vazio derivada desta análise

**Se dados existem mas são esparsos (< 3 itens ou todos com valor mínimo), mostrar igualmente — dados esparsos + destaques sempre melhor que vazio.** Exemplo: 4 artilheiros com 1 gol cada → mostrar artilheiros + destaques da temporada.

---

## Checklist de design para novos componentes

Antes de finalizar qualquer componente novo:

- [ ] Usa tokens CSS da paleta Scout — sem hex hardcoded
- [ ] Testado em 390px (mobile) e 1280px (desktop)
- [ ] Dark mode consistente — sem fundo branco acidental
- [ ] Eventos de partida sempre atribuídos ao time correto
- [ ] Odds sempre com disclaimer de responsabilidade
- [ ] Ads nunca em telas de ação (ao vivo, draft)
- [ ] Animações respeitam `prefers-reduced-motion`
- [ ] Cores de zonas de classificação lidas do banco — nunca por posição hardcoded
- [ ] Crests de times usam `teams.colors` do banco — nunca hardcoded por time
- [ ] Acessibilidade: contraste mínimo 4.5:1 para texto sobre backgrounds
- [ ] Animações de celebração usam `teams.colors` — nunca cores fixas
- [ ] Edge case de luminância verificado para times com cores escuras
- [ ] Labels de celebração lidos de `sport_stat_schemas` com locale correto
