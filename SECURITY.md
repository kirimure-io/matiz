# Política de Segurança

## Versões Suportadas

Apenas a release estável mais recente e a branch `main` recebem correções de segurança.

| Versão | Suporte |
| :--- | :---: |
| `0.6.x` (atual) | ✅ |
| `< 0.6.0` | ❌ |

## Modelo de Segurança do Matiz

O **Matiz** foi projetado com superfície mínima de ataque:
- **Zero dependências externas** (`100%` biblioteca padrão do Go).
- **100% offline**: não realiza requisições de rede em tempo de execução.
- **Sem privilégios elevados**: o agendador solar roda no escopo do usuário (`systemd --user`, `launchd` ou `schtasks`).
- **Edição segura**: altera apenas blocos demarcados (`# >>> matiz >>>` / `# <<< matiz <<<`), preservando backups `.bak`.

## Como Reportar uma Vulnerabilidade

Por favor, **não** abra uma issue pública para relatar vulnerabilidades de segurança.

Utilize o fluxo privado do GitHub:
- **[Reportar vulnerabilidade via GitHub Security Advisories](https://github.com/kirimure/matiz/security/advisories/new)**

Inclua, se possível:
- Versão do `matiz` (`matiz version`) e sistema operacional.
- Descrição clara do impacto e passos para reproduzir.

Nosso objetivo é confirmar o recebimento em até **72 horas** e publicar uma correção ou mitigação o quanto antes.
