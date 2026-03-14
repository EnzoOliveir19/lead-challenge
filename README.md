# Lead Challenge — ONCar

Página de listagem de veículos com geração de leads.

## Como executar
```bash
go run cmd/main.go
```

Acesse `http://localhost:8080`

## Como rodar os testes
```bash
go test ./internal/application/...
```

---

## Decisões técnicas

### Por que Go?

O desafio pedia Go como linguagem principal. Além disso, Go é a linguagem que a ONCar usa no Senna — a API principal do produto — 

### Por que `http.ServeMux` em vez do Gin?

Este projeto tem 4 rotas simples servindo HTML. Usar o Gin aqui eu teria que utilizar um framework externo sem necesisdade, é tipo usar um caminhão pra ir na padaria. O `http.ServeMux` já vem na biblioteca padrão do Go e resolve o problema sem precisar de dependências externas. Para projetos maiores com APIs REST, múltiplos middlewares e respostas JSON complexas, o Gin faria mais sentido Como no Senna.

### Por que Clean Architecture?

Separei o projeto em quatro camadas, cada um com sua responsabilidade:

- `domain/` → define o que as coisas **são** — as structs de `Vehicle` e `Lead`
- `application/` → define o que as coisas **fazem** — as regras de negócio e validações
- `adapters/` → define como o sistema **recebe** requisições — handlers e rotas HTTP
- `infra/` → define onde os dados **ficam** — repositórios em memória

Essa separação segue o que foi pedido pelo desafio, uma boa pratica de programação como o SOLID — Single Responsibility. Cada camada tem uma razão pra existir. Se amanhã quisermos trocar o banco de dados, só mexemos na `infra/` sem tocar nas regras de negócio. Se quisermos trocar o framework HTTP, só mexemos nos `adapters/`.

### Validações implementadas

No `lead_service.go` implementei as seguintes regras antes de salvar um lead:

- Nome, email e telefone são obrigatórios
- Email deve conter `@`
- Veículo deve existir no repositório
- Não é permitido cadastrar dois leads com o mesmo email para o mesmo veículo — evita desperdício de mão de obra com dois consultores atendendo o mesmo cliente para o mesmo carro

### Melhorias futuras

- **CPF em vez de email** como identificador único de lead — um cliente pode ter vários emails mas um CPF só
- **API de cidades brasileiras** no formulário de contato
- **Banco de dados PostgreSQL** em vez de repositório em memória — os dados somem quando o servidor reinicia
- **Fila SQS** para processamento assíncrono de leads — quando um lead chega via HTTP, cai numa fila e um worker processa.
- **Upload de imagem** em vez de URL — aq precisa de um lugar para armazenamento de arquivos 