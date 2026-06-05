# SKILL.md — Scout Frontend (Next.js)

Instruções para sessões de desenvolvimento frontend do Scout.
Leia este arquivo inteiro antes de escrever qualquer código.

---

## Contexto do projeto

- Working directory: `/Volumes/KINGSTON/Projects/sports_app`
- `apps/scores/` → scores.scout.app (live scores, histórico, stats)
- `apps/fantasy/` → fantasy.scout.app (fantasy engine, draft ao vivo)
- `packages/ui/` → design system compartilhado (Shadcn base + tokens Scout)
- `packages/shared/` → tipos TypeScript compartilhados com o backend
- Next.js 15 App Router, Tailwind CSS, Shadcn/ui, Zustand, TanStack Query
- Ver `CLAUDE.md` na raiz para schema, paleta de cores e referências de design

---

## Estrutura interna de apps/scores e apps/fantasy

```
apps/scores/
├── app/
│   ├── layout.tsx            # layout raiz — security headers, ads script condicional
│   ├── page.tsx              # home — live feed
│   ├── matches/
│   │   └── [id]/
│   │       └── page.tsx      # tela expandida de partida
│   ├── teams/
│   │   └── [id]/
│   │       └── page.tsx      # página histórica do time (SSR para SEO)
│   └── standings/
│       └── [competitionId]/
│           └── page.tsx      # classificação com zonas visuais
├── components/
│   ├── match-card/           # card colapsável (padrão MLB)
│   ├── match-detail/         # tabs: Stats | Timeline | Escalação | H2H
│   ├── standings-table/      # tabela com zonas coloridas
│   ├── odds-widget/          # odds ao vivo do parceiro (link rastreado)
│   └── live-dot/             # dot pulsante ao vivo
├── lib/
│   ├── api.ts                # cliente fetch para apps/api
│   ├── ws.ts                 # cliente WebSocket para live updates
│   └── affiliate.ts          # geração de links rastreados
└── tests/
    ├── components/           # Vitest + Testing Library
    └── e2e/                  # Playwright
```

---

## Design system — paleta Scout (obrigatório)

Usar sempre as variáveis CSS definidas em `packages/ui/tokens.css`.
Nunca hardcodar valores hex no código de componentes.

```css
/* tokens.css — fonte da verdade */
--color-carbon:   #0E1117;  /* background primário */
--color-ink:      #141B22;  /* cards */
--color-slate:    #1C2730;  /* inputs, hover */
--color-signal:   #00C896;  /* ao vivo, playoffs, confirmações */
--color-live:     #00E8B0;  /* dot pulsante ao vivo */
--color-alert:    #FF4D4D;  /* erro, rebaixamento, cartão vermelho */
--color-gold:     #FACC15;  /* fantasy, odds, wild card, campeão */
--color-frost:    #E8EAF0;  /* texto primário */
--color-blue:     #378ADD;  /* time visitante nas stat bars */
--color-purple:   #C084FC;  /* afiliação, receita */
--color-orange:   #FF8A4C;  /* histórico, séries */
```

Classes Tailwind mapeadas (definidas em `packages/config/tailwind.config.ts`):
```
bg-carbon, bg-ink, bg-slate
text-signal, text-gold, text-alert, text-frost
border-signal, border-gold
```

---

## Padrões obrigatórios

### SSR vs Client Components

```tsx
// Páginas de histórico e classificação — SSR para SEO
// app/teams/[id]/page.tsx
export default async function TeamPage({ params }: { params: { id: string } }) {
    // Fetch server-side — ranqueia no Google
    const team = await fetchTeam(params.id)
    const history = await fetchTeamHistory(params.id)

    return <TeamHistoryView team={team} history={history} />
}

// Componentes com live data — client
'use client'
// app/components/match-card/live-score.tsx
export function LiveScore({ matchId }: { matchId: string }) {
    const score = useLiveScore(matchId) // hook com WebSocket
    return <span className="text-signal">{score.home} – {score.away}</span>
}
```

### Odds widget — afiliação

```tsx
// SEMPRE usar o componente OddsWidget do packages/ui
// NUNCA linkar direto para a casa de apostas sem rastrear

import { OddsWidget } from '@scout/ui'

// O componente internamente:
// 1. Gera aff_tag via lib/affiliate.ts
// 2. Registra click em POST /affiliate/clicks
// 3. Só então redireciona via window.open
<OddsWidget
    matchId={match.id}
    partner="betano"
    odds={liveOdds}
/>
```

### Ads — condicional por tier

```tsx
// app/layout.tsx
// Nunca injetar script de ads para usuários Pro
import { getUser } from '@/lib/auth'

export default async function RootLayout({ children }) {
    const user = await getUser()
    const showAds = !user || user.subscription_tier === 'free'

    return (
        <html>
            <head>
                {showAds && (
                    <script
                        async
                        src="https://pagead2.googlesyndication.com/pagead/js/adsbygoogle.js"
                        data-ad-client={process.env.NEXT_PUBLIC_ADSENSE_CLIENT_ID}
                    />
                )}
            </head>
            <body>{children}</body>
        </html>
    )
}
```

### WebSocket — reconexão automática

```tsx
// lib/ws.ts — padrão obrigatório para live data
export function useLiveMatch(matchId: string) {
    const [data, setData] = useState<MatchUpdate | null>(null)

    useEffect(() => {
        let ws: WebSocket
        let reconnectTimer: NodeJS.Timeout

        function connect() {
            ws = new WebSocket(`${process.env.NEXT_PUBLIC_WS_URL}/matches/${matchId}`)

            ws.onmessage = (e) => setData(JSON.parse(e.data))

            ws.onclose = () => {
                // Reconectar após 3s — não mostrar erro para o usuário
                reconnectTimer = setTimeout(connect, 3000)
            }
        }

        connect()
        return () => {
            clearTimeout(reconnectTimer)
            ws?.close()
        }
    }, [matchId])

    return data
}
```

### Cookies e auth — segurança

```tsx
// NUNCA armazenar JWT em localStorage
// SEMPRE usar cookies HttpOnly via API route

// app/api/auth/login/route.ts
export async function POST(req: Request) {
    const { email, password } = await req.json()
    const token = await authService.login(email, password)

    const response = NextResponse.json({ ok: true })
    response.cookies.set('scout_token', token, {
        httpOnly: true,       // inacessível via JS — protege contra XSS
        secure: true,         // apenas HTTPS
        sameSite: 'strict',   // protege contra CSRF
        maxAge: 60 * 60 * 24, // 24h
        path: '/',
    })
    return response
}
```

### Security headers — next.config.ts obrigatório

```ts
// apps/scores/next.config.ts
const securityHeaders = [
    { key: 'X-DNS-Prefetch-Control',    value: 'on' },
    { key: 'X-Frame-Options',           value: 'DENY' },
    { key: 'X-Content-Type-Options',    value: 'nosniff' },
    { key: 'Referrer-Policy',           value: 'strict-origin-when-cross-origin' },
    { key: 'Permissions-Policy',        value: 'camera=(), microphone=(), geolocation=()' },
    {
        key: 'Strict-Transport-Security',
        value: 'max-age=63072000; includeSubDomains; preload',
    },
    {
        key: 'Content-Security-Policy',
        value: [
            "default-src 'self'",
            "script-src 'self' https://pagead2.googlesyndication.com",
            "style-src 'self' 'unsafe-inline'",
            "img-src 'self' data: https://cdn.scout.app",
            "connect-src 'self' wss://api.scout.app",
            "frame-ancestors 'none'",
        ].join('; '),
    },
]

export default {
    async headers() {
        return [{ source: '/(.*)', headers: securityHeaders }]
    },
}
```

---

## Componentes principais — comportamentos esperados

### MatchCard (padrão MLB)

- Fechado por padrão: mostra times, placar, tempo/inning
- Click expande inline com animação (max-height transition)
- Estado expandido/colapsado em memória por sessão (não persistir)
- Futebol expandido: eventos por time (casa esquerda, visitante direita) + stat bars
- MLB expandido: box score por inning + diamond de bases + count (B/S/O)
- NHL expandido: score por período + shots on goal + power play status

### StandingsTable

- Zonas coloridas lidas de `standing_zones` — nunca hardcodar cores por posição
- NHL: tabela separada por divisão, seeds exibidos, clinch badges
- Brasileirão: tabela flat com 4 zonas (Libertadores, Libertadores pré, Sul-Americana, Rebaixamento)
- Coluna `form`: últimos 5 resultados como badges W/D/L/OTW/OTL

### OddsWidget

- Sempre com disclaimer "Aposte com responsabilidade · +18 · Parceiro regulamentado"
- Odds piscam verde/vermelho quando mudam (animação ≤500ms)
- Visível para todos os tiers (free e Pro) — são dados úteis, não ads intrusivos
- Click sempre passa por `lib/affiliate.ts` antes de redirecionar

### DraftRoom (fantasy.scout.app)

- Timer regressivo: verde (>20s) → amarelo (≤20s) → vermelho piscante (≤10s)
- Fila de managers com avatar colorido nas cores do fantasy team
- Pick de jogador move para roster com animação + atualiza feed
- Seletor de cores do fantasy team persiste via PATCH /fantasy/teams/:id

---

## Testes — obrigatório por PR

### Testes de componentes (Vitest + Testing Library)

```tsx
// tests/components/match-card.test.tsx
import { render, screen, fireEvent } from '@testing-library/react'
import { MatchCard } from '@/components/match-card'
import { fixtures } from '../fixtures'

describe('MatchCard', () => {
    it('shows only score when collapsed', () => {
        render(<MatchCard match={fixtures.liveMatch} />)
        expect(screen.getByText('3 – 1')).toBeInTheDocument()
        expect(screen.queryByText('Posse')).not.toBeInTheDocument()
    })

    it('expands on click to show stats', () => {
        render(<MatchCard match={fixtures.liveMatch} />)
        fireEvent.click(screen.getByRole('button', { name: /expandir/i }))
        expect(screen.getByText('Posse')).toBeInTheDocument()
    })

    it('attributes goal to correct team', () => {
        render(<MatchCard match={fixtures.liveMatch} expanded />)
        const homeEvents = screen.getByTestId('home-events')
        expect(homeEvents).toHaveTextContent('Vini Jr.')
        // Haaland é do visitante — não deve aparecer no lado do home
        expect(homeEvents).not.toHaveTextContent('Haaland')
    })
})
```

### Testes E2E (Playwright)

```ts
// tests/e2e/affiliate-click.spec.ts
test('affiliate click is tracked before redirect', async ({ page }) => {
    await page.goto('/matches/cl-real-city')

    // Interceptar chamada de rastreamento
    const trackingCall = page.waitForRequest(
        req => req.url().includes('/affiliate/clicks') && req.method() === 'POST'
    )

    await page.click('[data-testid="odds-betano-home"]')
    const req = await trackingCall

    const body = JSON.parse(req.postData() ?? '{}')
    expect(body.partner).toBe('betano')
    expect(body.match_id).toBeTruthy()
})

// tests/e2e/auth-protection.spec.ts
test('protected routes redirect to login without token', async ({ page }) => {
    await page.goto('/fantasy/draft/league-123')
    await expect(page).toHaveURL(/\/login/)
})
```

### Checklist de segurança obrigatório por PR

- [ ] JWT nunca em localStorage — sempre cookie HttpOnly
- [ ] Cookies com `secure: true`, `sameSite: 'strict'`
- [ ] Security headers presentes em next.config.ts e testados via Playwright
- [ ] Ads não são injetados para usuários `subscription_tier: pro`
- [ ] Todo clique em odds passa por `lib/affiliate.ts` (não link direto)
- [ ] Páginas protegidas redirecionam sem token (teste E2E)
- [ ] Nenhum dado sensível em query params de URL
- [ ] CSP não tem `unsafe-eval` nem `unsafe-inline` no script-src
- [ ] Componentes com dados de usuário testados para não vazar dados de outros usuários

---

## SEO — regras para pages SSR

```tsx
// Toda page.tsx com conteúdo indexável deve ter metadata
export const metadata: Metadata = {
    title: 'Flamengo × Botafogo — Histórico de Confrontos | Scout',
    description: 'H2H completo, últimos 20 jogos, stats de cada partida.',
    openGraph: {
        title: 'Flamengo × Botafogo',
        description: 'Histórico completo de confrontos com stats.',
        images: [{ url: 'https://cdn.scout.app/og/fla-bot.jpg' }],
    },
}

// URLs amigáveis para Google:
// /times/flamengo/historico
// /confrontos/flamengo-vs-botafogo
// /classificacao/brasileirao-serie-a-2025
// (não usar IDs de banco em URLs públicas)
```

---

## Comandos úteis

```bash
# Rodar scores em dev
cd apps/scores && npm run dev

# Rodar fantasy em dev
cd apps/fantasy && npm run dev

# Rodar tudo via Turborepo
turbo dev

# Testes unitários
npm run test --workspace=apps/scores

# Testes E2E
npm run test:e2e --workspace=apps/scores

# Build de produção (testar antes de PR)
turbo build

# Type check
turbo type-check

# Lint
turbo lint
```
