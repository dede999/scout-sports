# ADR 002 — Next.js em vez de Angular para o frontend

**Status:** Aceito

## Contexto
Scout depende de SEO orgânico para o funil de afiliação (páginas de H2H e histórico
ranqueando no Google). Precisa de um design system rico com componentes prontos.

## Decisão
Next.js 15 com App Router. SSR nativo para páginas de histórico (SEO), client
components para live scores. Shadcn/ui como base de componentes.

## Consequências
- SEO de primeira classe sem configuração extra
- Curva de aprendizado se vindo do Angular
- Angular permanece no projeto Oman (B2B sem necessidade de SEO)
