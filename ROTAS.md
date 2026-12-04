# 📚 Documentação das Rotas - FlashQuest API

**Base URL:** `http://localhost:8080`

---

## Inventário de Rotas

Esta seção lista todas as rotas registradas pelo servidor. As rotas marcadas como protegidas exigem autenticação Bearer (JWT).

### Autenticação

| Método | Endpoint | Acesso | Descrição |
| --- | --- | --- | --- |
| `POST` | `/api/auth/register` | Público | Registra um usuário. |
| `POST` | `/api/auth/login` | Público | Autentica um usuário e inicia uma sessão. |

### Questões

| Método | Endpoint | Acesso | Descrição |
| --- | --- | --- | --- |
| `POST` | `/questions` | Público | Cria uma questão ou um lote de questões. |
| `GET` | `/questions` | Público | Lista questões com filtros e paginação. |
| `GET` | `/questions/filters` | Público | Retorna os filtros disponíveis para questões. |
| `POST` | `/questions/by-ids` | Público | Busca questões pelos IDs enviados no corpo. |
| `GET` | `/questions/{id}` | Público | Retorna uma questão pelo ID. |
| `DELETE` | `/questions/{id}` | Público | Exclui uma questão pelo ID. |

### Opções de Questão

| Método | Endpoint | Acesso | Descrição |
| --- | --- | --- | --- |
| `POST` | `/questions/{id}/question-options` | Público | Cria opções para uma questão. |
| `GET` | `/questions/{id}/question-options` | Público | Lista as opções de uma questão. |
| `POST` | `/question-options/by-ids` | Público | Busca opções pelos IDs enviados no corpo. |

### Listas de Questões

| Método | Endpoint | Acesso | Descrição |
| --- | --- | --- | --- |
| `POST` | `/question-sets` | Público | Cria uma lista de questões. |
| `GET` | `/question-sets` | Público | Lista listas com filtros e paginação. |
| `GET` | `/question-sets/{id}` | Público | Retorna uma lista pelo ID. |
| `GET` | `/question-sets/{id}/questions` | Público | Retorna as questões da lista; use `?fields=id` para obter somente os IDs. |

### Fontes, Exames e IA

| Método | Endpoint | Acesso | Descrição |
| --- | --- | --- | --- |
| `POST` | `/sources` | Público | Cria uma fonte de exame. |
| `POST` | `/exam` | Público | Cria um exame e sua lista de questões. |
| `POST` | `/ai/gen-question` | Público | Solicita a geração de uma questão por IA. |
| `POST` | `/ai/gen-questionset` | Público | Gera uma lista de questões por IA. |

### Usuário, Respostas e Submissões

| Método | Endpoint | Acesso | Descrição |
| --- | --- | --- | --- |
| `GET` | `/users/me` | Protegido | Retorna o usuário autenticado. |
| `POST` | `/classrooms` | Protegido | Cria uma turma privada e ativa; o criador passa a ser o responsável. |
| `GET` | `/classrooms` | Protegido | Lista turmas do usuário autenticado (criadas, com participação ativa ou como colaborador). |
| `PUT` | `/classrooms/{id}/status` | Responsável/colaborador/Admin | Ativa ou arquiva uma turma (`active` ou `archived`). |
| `POST` | `/classrooms/{id}/participants` | Responsável/colaborador/Admin | Adiciona um usuário como participante da turma. |
| `GET` | `/classrooms/{id}/participants` | Responsável/colaborador/Admin | Lista participantes e status; `?include=name,email` inclui nome e e-mail. |
| `DELETE` | `/classrooms/{id}/participants/{userID}` | Responsável/colaborador/Admin | Remove logicamente o participante, revogando acesso sem apagar seu histórico. |
| `POST` | `/classrooms/{id}/invitations` | Responsável/colaborador/Admin | Cria link individual de convite com validade de sete dias; aceita `email` opcional ou `user_id` legado. |
| `GET` | `/classrooms/{id}/invitations` | Responsável/colaborador/Admin | Lista convites com status (`pending`, `accepted`, `revoked` ou `expired`). |
| `DELETE` | `/classrooms/{id}/invitations/{invitationID}` | Responsável/colaborador/Admin | Revoga convite pendente. |
| `GET` | `/classroom-invitations/{token}` | Público | Exibe a turma associada a um link válido, sem expor o e-mail do destinatário. |
| `POST` | `/classroom-invitations/{token}/accept` | Usuário autenticado | Aceita convite válido e cria/reativa a participação; IDs numéricos antigos continuam aceitos. |
| `POST` | `/classrooms/{id}/collaborators` | Responsável/Admin | Concede a um usuário acesso de gestão à turma. |
| `GET` | `/classrooms/{id}/collaborators` | Responsável/colaborador/Admin | Lista colaboradores ativos. |
| `DELETE` | `/classrooms/{id}/collaborators/{userID}` | Responsável/Admin | Revoga o acesso de um colaborador. |
| `POST` | `/classrooms/{id}/activities` | Responsável/colaborador/Admin | Cria atividade a partir de uma lista, congela uma versão imutável e aceita `deadline_at` opcional. |
| `GET` | `/classrooms/{id}/activities` | Responsável/colaborador/participante ativo/Admin | Lista atividades, prazo e questões/alternativas congeladas, sem expor o gabarito. |
| `PUT` | `/classrooms/{id}/activities/{activityID}/status` | Responsável/colaborador/Admin | Encerra (`inactive`) ou reabre (`active`) atividade. |
| `GET` | `/classrooms/{id}/activities/{activityID}/results` | Responsável/colaborador/Admin | Lista submissões da atividade com classificação de prazo e participantes pendentes. |
| `GET` | `/classrooms/{id}/submissions` | Responsável/colaborador/Admin | Consulta os resultados das submissões da turma; aceita filtro opcional `activity_id`. |
| `GET` | `/answers/performance` | Protegido | Retorna o desempenho do usuário por matéria. |
| `GET` | `/answers/overall-performance` | Protegido | Retorna o desempenho geral do usuário. |
| `POST` | `/submissions` | Protegido | Cria uma submissão com as respostas do usuário. |
| `GET` | `/submissions` | Protegido | Lista as submissões do usuário autenticado. |
| `GET` | `/submissions/{id}` | Dono/responsável/colaborador/Admin | Retorna uma submissão; participante não dono não pode consultar detalhes de outros. |

Para submeter a uma atividade, inclua `activity_id` no corpo de `POST /submissions`. O usuário deve ser participante ativo; a lista e as opções são validadas contra o snapshot associado à atividade. Cada participante pode enviar apenas uma submissão por atividade; uma tentativa duplicada retorna `409 Conflict`. Sem `activity_id`, a submissão continua sendo independente, pode ser repetida e não é contabilizada para nenhuma atividade.

Ao criar uma atividade, `deadline_at` é opcional e deve ser uma data/hora RFC 3339, por exemplo `2026-12-10T23:59:00-03:00`. O prazo vencido não bloqueia submissões: os resultados classificam cada submissão como `on_time`, `late` ou `no_deadline`; participantes ativos sem submissão aparecem como `pending`. Use `GET /classrooms/{id}/activities/{activityID}/results` para consultar a classificação. O endpoint inclui também submissões históricas de participantes removidos, mas não marca participantes inativos sem submissão como pendentes.

A atribuição cria um novo snapshot da lista original, incluindo texto, alternativas, gabarito e ordem. Alterações posteriores na lista não modificam atividades já criadas. Para mudar o conteúdo, crie outra atividade; submissões diretas à lista, sem `activity_id`, não satisfazem atividade alguma nem são vinculadas retroativamente.

Turmas são privadas por padrão; somente o responsável, colaboradores ativos, participantes ativos e Admins têm acesso conforme suas permissões. Colaboradores têm as mesmas permissões operacionais do responsável na turma, incluindo gerir participantes/atividades e consultar resultados, mas não podem excluir a turma. Somente o responsável ou um Admin pode conceder ou revogar esse vínculo. Participantes podem consultar apenas as próprias submissões; responsáveis e colaboradores podem consultar detalhes quando a submissão está vinculada à turma autorizada.

A remoção de participante altera o vínculo para `inactive`, sem excluir o participante nem suas submissões/respostas históricas. O vínculo inativo perde acesso à turma e às atividades, e só pode voltar a acessar após ser adicionado novamente. Não há transferência de responsabilidade no MVP.

Convites expiram após sete dias e são de uso único. `POST /classrooms/{id}/invitations` pode receber `{"email":"aluno@sempreceub.com"}` para restringir o aceite a uma conta com esse e-mail, `{"user_id":123}` para manter o fluxo legado associado a uma conta, ou `{}` para gerar um link genérico individual. A resposta de criação contém o `token` em texto puro uma única vez; o banco guarda somente o hash. O frontend deve montar e compartilhar o link (ou enviá-lo por e-mail); o backend não envia e-mails.

Antes do login/cadastro, o frontend pode consultar `GET /classroom-invitations/{token}` para exibir `classroom_name`. Depois do login ou cadastro, deve chamar `POST /classroom-invitations/{token}/accept` com o JWT. Convites direcionados a e-mail só podem ser aceitos por uma conta com o mesmo endereço; link genérico pode ser aceito por qualquer conta autenticada. O vínculo de participante é independente do domínio do e-mail e não altera o papel global da conta. Convites expirados ou revogados retornam `410 Gone`; convites já aceitos retornam `409 Conflict`.

O cadastro continua sujeito à política global de domínio: `POST /api/auth/register` responde `422 ROLE_DOMAIN_NOT_ALLOWED` quando o endereço não é permitido. O frontend deve mostrar esse erro e não tentar aceitar o convite sem uma conta autenticada; a tentativa de cadastro não cria usuário nem vínculo de participante. Uma conta existente pode aceitar um convite independentemente do domínio, desde que corresponda ao e-mail vinculado quando houver.

Encerrar uma atividade impede novas submissões, mas preserva a atividade e seus resultados para consulta histórica.

### Documentação

| Método | Endpoint | Acesso | Descrição |
| --- | --- | --- | --- |
| `GET` | `/swagger/` | Público | Exibe a documentação interativa da API. |

> Não há rotas registradas para `POST` ou `GET /questions/{id}/answers`, nem para `/question-sets/{id}/question-ids`. Para respostas de questões, o projeto disponibiliza submissões e consultas de desempenho; os IDs das questões de uma lista são obtidos em `/question-sets/{id}/questions?fields=id`.

---

## 📋 Índice
1. [Questões (Questions)](#questões-questions)
2. [Opções de Questão (QuestionOptions)](#opções-de-questão-questionoptions)
3. [Listas de Exercícios (Question Sets)](#listas-de-exercícios-question-sets)
4. [Fontes de Exame (Sources)](#fontes-de-exame-sources)
5. [Exames (Exams)](#exames-exams)
6. [Inteligência Artificial (AI)](#inteligência-artificial-ai)

---

## 🎯 Questões (Questions)

### 1. Criar Questão
**`POST /questions`**

Cria uma única questão. Aceita apenas um objeto; para criar várias questões use `POST /questions/batch`.

**Headers:**
```
Content-Type: application/json
```

**Body (Uma única questão):**
```json
{
  "statement": "Qual é a capital do Brasil?",
  "subject_id": 1,
  "user_id": 1,
  "source_exam_instance_id": 1,
  "question_options": [
    {
      "text": "Brasília",
      "is_correct": true
    },
    {
      "text": "Rio de Janeiro",
      "is_correct": false
    },
    {
      "text": "São Paulo",
      "is_correct": false
    }
  ]
}
```

**Response (201 Created) - `POST /questions`:**
```json
{
  "id": 11,
  "statement": "Qual é a capital do Brasil?",
  "subject_id": 1,
  "user_id": 1,
  "source_exam_instance_id": 1,
  "created_at": "2025-04-17T10:30:00Z",
  "updated_at": "2025-04-17T10:30:00Z",
  "subject": null,
  "user": null,
  "source": null,
  "answers": null
}
```

### 1.1. Criar Questões em Lote
**`POST /questions/batch`**

Cria múltiplas questões. Aceita apenas um array não vazio de objetos. As questões são criadas em ordem: se uma delas for inválida ou falhar, as anteriores permanecem criadas.

**Headers:**
```
Content-Type: application/json
```

**Body:**
```json
[
  {
    "statement": "Pergunta 1?",
    "subject_id": 1,
    "user_id": 1
  },
  {
    "statement": "Pergunta 2?",
    "subject_id": 2,
    "user_id": 2
  }
]
```

**Response (201 Created) - `POST /questions/batch` (sempre um array):**
```json
[
  {
    "id": 11,
    "statement": "Pergunta 1?",
    "subject_id": 1,
    "user_id": 1,
    "created_at": "2025-04-17T10:30:00Z",
    "updated_at": "2025-04-17T10:30:00Z"
  },
  {
    "id": 12,
    "statement": "Pergunta 2?",
    "subject_id": 2,
    "user_id": 2,
    "created_at": "2025-04-17T10:31:00Z",
    "updated_at": "2025-04-17T10:31:00Z"
  }
]
```

---

### 2. Listar Questões (Com Filtros e Paginação)
**`GET /questions`**

Lista todas as questões com suporte a paginação, filtros e includes.

**Query Parameters:**
- `page` (default: 1) - Número da página
- `perPage` (default: 10, máximo: 100) - Itens por página
- `orderBy` (default: "created_at desc") - Ordenação
- `include` (comma-separated) - Inclui relacionamentos: "question-options", "user", "subject", "source"
- `source` - Filtra pela fonte de exame (pode incluir questões de qualquer instância dessa fonte)
- `source_exam_instance_id` - Filtra por uma instância específica da fonte de exame
- `subject_id` - Filtro por disciplina
- `user_id` - Filtro por usuário

**Exemplos:**
```
GET http://localhost:8080/questions
GET http://localhost:8080/questions?page=1&perPage=5
GET http://localhost:8080/questions?source=2
GET http://localhost:8080/questions?source_exam_instance_id=4
GET http://localhost:8080/questions?source=2&source_exam_instance_id=4
GET http://localhost:8080/questions?include=question-options,user&subject_id=1
GET http://localhost:8080/questions?orderBy=id asc&user_id=1
GET http://localhost:8080/questions?include=question-options,user,subject,source&page=2&perPage=20
```

### Filtros disponíveis para questões
**`GET /questions/filters`**

Retorna as disciplinas, fontes, instâncias de prova e anos disponíveis. Cada item em `source_exam_instances` contém `source_id`, permitindo filtrar as instâncias pela fonte selecionada sem uma chamada adicional.

**Exemplo de resposta (200 OK):**
```json
{
  "subjects": [
    { "id": 1, "name": "Direito Civil" }
  ],
  "sources": [
    { "id": 2, "name": "OAB" }
  ],
  "source_exam_instances": [
    { "id": 4, "source_id": 2, "year": 2024, "edition": 41, "phase": 1 }
  ],
  "years": [2024, 2023]
}
```

Use `source_exam_instance_id` em `GET /questions` para filtrar uma instância específica.

**Response (200 OK):**
```json
{
  "data": [
    {
      "id": 1,
      "created_at": "2025-04-16T15:20:00Z",
      "updated_at": "2025-04-16T15:20:00Z",
      "statement": "A Constituição Federal de 1988 é considerada uma constituição:",
      "subject": {
        "id": 1,
        "name": "Direito Constitucional"
      },
      "user": {
        "id": 1,
        "name": "João Silva",
        "email": "joao.silva@test.com"
      },
      "source": {
        "id": 1,
        "name": "OAB - Exame de Ordem Unificado",
        "type": "Exame",
        "metadata": {
          "year": 2024,
          "edition": 35,
          "phase": 1
        }
      },
      "question_options": [
        {
          "id": 1,
          "text": "Rígida",
          "is_correct": true,
          "question_id": 1
        }
      ]
    }
  ],
  "pagination": {
    "page": 1,
    "per_page": 10,
    "total": 10,
    "total_pages": 1
  }
}
```

---

### 3. Buscar Questões por IDs
**`POST /questions/by-ids`**

Retorna múltiplas questões a partir de uma lista de IDs.

**Body:**
```json
{
  "ids": [1, 3, 5, 7]
}
```

**Response (200 OK):**
```json
[
  {
    "id": 1,
    "statement": "A Constituição Federal de 1988 é considerada uma constituição:",
    "subject_id": 1,
    "user_id": 1,
    "created_at": "2025-04-16T15:20:00Z",
    "updated_at": "2025-04-16T15:20:00Z"
  },
  {
    "id": 3,
    "statement": "O homicídio é punido com pena de:",
    "subject_id": 2,
    "user_id": 2,
    "created_at": "2025-04-16T15:21:00Z",
    "updated_at": "2025-04-16T15:21:00Z"
  }
]
```

---

### 4. Obter Questão Específica
**`GET /questions/{id}`**

Retorna uma questão específica com opção de incluir relacionamentos.

**Query Parameters:**
- `include` (comma-separated) - "question-options", "user", "subject", "source"

**Exemplos:**
```
GET http://localhost:8080/questions/1
GET http://localhost:8080/questions/1?include=question-options,user,subject,source
```

**Response (200 OK):**
```json
{
  "id": 1,
  "created_at": "2025-04-16T15:20:00Z",
  "updated_at": "2025-04-16T15:20:00Z",
  "statement": "A Constituição Federal de 1988 é considerada uma constituição:",
  "subject": {
    "id": 1,
    "name": "Direito Constitucional"
  },
  "user": {
    "id": 1,
    "name": "João Silva",
    "email": "joao.silva@test.com"
  },
  "source": {
    "id": 1,
    "name": "OAB - Exame de Ordem Unificado",
    "type": "Exame",
    "metadata": {
      "year": 2024,
      "edition": 35,
      "phase": 1
    }
  },
  "question_options": [
    {
      "id": 1,
      "text": "Rígida",
      "is_correct": true,
      "question_id": 1
    },
    {
      "id": 2,
      "text": "Flexível",
      "is_correct": false,
      "question_id": 1
    }
  ]
}
```

---

### 5. Deletar Questão
**`DELETE /questions/{id}`**

Remove uma questão do banco de dados.

**Exemplo:**
```
DELETE http://localhost:8080/questions/11
```

**Response (204 No Content ou 200 OK):**
```json
{
  "message": "Question deleted successfully"
}
```

---

## 💬 Opções de Questão (QuestionOptions)

### 1. Adicionar Opções a uma Questão
**`POST /questions/{id}/question-options`**

Cria múltiplas opções para uma questão existente.

**Body:**
```json
[
  {
    "text": "Alternativa A",
    "is_correct": true
  },
  {
    "text": "Alternativa B",
    "is_correct": false
  },
  {
    "text": "Alternativa C",
    "is_correct": false
  },
  {
    "text": "Alternativa D",
    "is_correct": false
  }
]
```

**Response (201 Created):**
```json
{
  "message": "Question options created successfully",
  "count": 4,
  "ids": [41, 42, 43, 44]
}
```

---

### 2. Listar Opções de uma Questão
**`GET /questions/{id}/question-options`**

Retorna todas as opções associadas a uma questão.

**Exemplo:**
```
GET http://localhost:8080/questions/1/question-options
```

**Response (200 OK):**
```json
[
  {
    "id": 1,
    "text": "Rígida",
    "is_correct": true,
    "question_id": 1
  },
  {
    "id": 2,
    "text": "Flexível",
    "is_correct": false,
    "question_id": 1
  },
  {
    "id": 3,
    "text": "Semi-rígida",
    "is_correct": false,
    "question_id": 1
  },
  {
    "id": 4,
    "text": "Mutável",
    "is_correct": false,
    "question_id": 1
  }
]
```

---

### 3. Buscar Opções por IDs
**`POST /question-options/by-ids`**

Retorna múltiplas opções de questão a partir de uma lista de IDs.

**Body:**
```json
{
  "question_option_ids": [1, 2, 5, 9]
}
```

**Response (200 OK):**
```json
[
  {
    "id": 1,
    "text": "Rígida",
    "is_correct": true,
    "question_id": 1
  },
  {
    "id": 2,
    "text": "Flexível",
    "is_correct": false,
    "question_id": 1
  },
  {
    "id": 5,
    "text": "Supremo Tribunal Federal (STF)",
    "is_correct": true,
    "question_id": 2
  }
]
```

---

## 📝 Listas de Exercícios (Question Sets)

### 1. Criar Lista de Exercícios
**`POST /question-sets`**

Cria uma nova lista de exercícios. Pode associar questões existentes ou criar novas.

**Body (Com questões existentes):**
```json
{
  "name": "OAB 2024 - Simulado 1",
  "type": "Simulado",
  "description": "Primeiro simulado completo para OAB 2024",
  "is_private": false,
  "user_id": 1,
  "questions": [1, 2, 3, 4, 5]
}
```

**Body (Criar com questões novas):**
```json
{
  "name": "Nova Lista com Questões",
  "type": "Lista de Exercícios",
  "description": "Cria questões e adiciona à lista em uma única operação",
  "is_private": true,
  "user_id": 2,
  "questions": [
    {
      "statement": "Pergunta criada inline 1?",
      "subject_id": 1,
      "user_id": 2
    },
    {
      "statement": "Pergunta criada inline 2?",
      "subject_id": 2,
      "user_id": 2
    }
  ]
}
```

**Response (201 Created):**
```json
{
  "id": 6,
  "name": "OAB 2024 - Simulado 1",
  "description": "Primeiro simulado completo para OAB 2024",
  "type": "Simulado",
  "user": null,
  "questions": null,
  "created_at": "2025-04-17T11:15:00Z",
  "is_private": false
}
```

---

### 2. Listar Listas de Exercícios (Paginado)
**`GET /question-sets`**

Lista todas as listas de exercícios com paginação e includes opcionais.

**Query Parameters:**
- `page` - Número da página
- `perPage` - Itens por página
- `include` - "user", "questions"

**Exemplos:**
```
GET http://localhost:8080/question-sets
GET http://localhost:8080/question-sets?page=1&perPage=5
GET http://localhost:8080/question-sets?page=1&perPage=5&include=questions
GET http://localhost:8080/question-sets?include=user,questions
```

**Response (200 OK):**
```json
[
  {
    "id": 1,
    "name": "Simulado OAB - Primeira Fase 2024",
    "description": "Questões de todas as disciplinas para primeira fase da OAB",
    "type": "Simulado",
    "user": {
      "id": 1,
      "name": "João Silva",
      "email": "joao.silva@test.com"
    },
    "questions": null,
    "created_at": "2025-04-16T16:00:00Z",
    "is_private": false
  },
  {
    "id": 2,
    "name": "Direito Constitucional - Fundamentals",
    "description": "Exercícios básicos de Direito Constitucional",
    "type": "Lista de Exercícios",
    "user": {
      "id": 2,
      "name": "Maria Santos",
      "email": "maria.santos@test.com"
    },
    "questions": null,
    "created_at": "2025-04-16T16:05:00Z",
    "is_private": true
  }
]
```

---

### 3. Obter Lista Específica com Questões
**`GET /question-sets/{id}`**

Retorna uma lista de exercícios completa com opção de incluir relacionamentos.

**Query Parameters:**
- `include` - "user", "questions"

**Exemplos:**
```
GET http://localhost:8080/question-sets/1
GET http://localhost:8080/question-sets/1?include=user,questions
```

**Response (200 OK):**
```json
{
  "id": 1,
  "name": "Simulado OAB - Primeira Fase 2024",
  "description": "Questões de todas as disciplinas para primeira fase da OAB",
  "type": "Simulado",
  "user": {
    "id": 1,
    "name": "João Silva",
    "email": "joao.silva@test.com"
  },
  "questions": [
    {
      "id": 1,
      "created_at": "2025-04-16T15:20:00Z",
      "updated_at": "2025-04-16T15:20:00Z",
      "statement": "A Constituição Federal de 1988 é considerada uma constituição:",
      "subject": null,
      "user": null,
      "source": null,
      "answers": null
    },
    {
      "id": 2,
      "created_at": "2025-04-16T15:21:00Z",
      "updated_at": "2025-04-16T15:21:00Z",
      "statement": "Qual é o órgão máximo do judiciário no Brasil?",
      "subject": null,
      "user": null,
      "source": null,
      "answers": null
    }
  ],
  "created_at": "2025-04-16T16:00:00Z",
  "is_private": false
}
```

---

### 4. Obter IDs das Questões de uma Lista
**`GET /question-sets/{id}/questions?fields=id`**

Retorna apenas os IDs das questões da lista.

**Exemplo:**
```
GET http://localhost:8080/question-sets/1/questions?fields=id
```

**Response (200 OK):**
```json
[1, 2, 3, 4, 5, 6, 7, 8, 9, 10]
```

---

### 5. Obter Questões Completas de uma Lista
**`GET /question-sets/{id}/questions`**

Retorna as questões completas da lista de exercícios.

**Exemplo:**
```
GET http://localhost:8080/question-sets/1/questions
```

**Response (200 OK):**
```json
[
  {
    "id": 1,
    "created_at": "2025-04-16T15:20:00Z",
    "updated_at": "2025-04-16T15:20:00Z",
    "statement": "A Constituição Federal de 1988 é considerada uma constituição:",
    "subject": null,
    "user": null,
    "source": null,
    "answers": null
  },
  {
    "id": 2,
    "created_at": "2025-04-16T15:21:00Z",
    "updated_at": "2025-04-16T15:21:00Z",
    "statement": "Qual é o órgão máximo do judiciário no Brasil?",
    "subject": null,
    "user": null,
    "source": null,
    "answers": null
  }
]
```

---

## 🗂️ Fontes de Exame (Sources)

### 1. Criar Fonte de Exame
**`POST /sources`**

Cria uma nova fonte de exame com sua instância.

**Body:**
```json
{
  "name": "CESPE 2024 - Magistratura",
  "type": "Banca Examinadora",
  "edition": 1,
  "phase": 1,
  "year": 2024
}
```

**Response (201 Created):**
```json
{
  "message": "Source Instance created successfully",
  "id": 6
}
```

---

## 🎓 Exames (Exams)

### 1. Criar Exame com Lista de Exercícios e Questões
**`POST /exam`**

Cria um exame completo com lista de exercícios e questões em uma única operação.

**Body:**
```json
{
  "exam": {
    "source_id": 1,
    "edition": 35,
    "phase": 2,
    "year": 2024
  },
  "list": {
    "name": "Exame Completo OAB 2024",
    "type": "Exame",
    "description": "Simulado com questões da OAB 2024",
    "is_private": false,
    "user_id": 1,
    "questions": [
      {
        "statement": "Qual é a base da República Federativa do Brasil?",
        "subject_id": 1,
        "user_id": 1,
        "answers": [
          {
            "text": "A soberania",
            "is_correct": true
          },
          {
            "text": "A democracia",
            "is_correct": false
          }
        ]
      }
    ]
  }
}
```

**Response (201 Created):**
```json
{
  "id": 3,
  "source_id": 1,
  "edition": 35,
  "phase": 2,
  "year": 2024,
  "created_at": "2025-04-17T12:00:00Z"
}
```

---

## 🤖 Inteligência Artificial (AI)

### 1. Gerar Questão via IA (Gemini)
**`POST /ai/gen-question`**

Gera uma questão utilizando a API do Gemini (requer GEMINI_API_KEY configurada).

**Importante:** A resposta é processada de forma assíncrona.

**Body:**
```json
{
  "text": "Gere uma questão sobre mandado de segurança no direito administrativo com 4 alternativas"
}
```

**Response:**
```
(Processamento assíncrono - não retorna resposta imediata)
```

---

### 2. Gerar Lista de Exercícios via IA
**`POST /ai/gen-questionset`**

Gera uma lista completa de exercícios utilizando a API do Gemini (requer GEMINI_API_KEY configurada).

**Importante:** A resposta é processada de forma assíncrona.

**Body:**
```json
{
  "text": "Crie um simulado com 10 questões sobre direito constitucional, incluindo tópicos como: constituição rígida, direitos fundamentais e organização dos poderes"
}
```

**Response:**
```
(Processamento assíncrono - não retorna resposta imediata)
```

---

## 🧪 Roteiro Recomendado de Testes

Execute os testes nesta ordem. As etapas de submissão exigem um token Bearer válido.

### 1. Criar Questão
```
POST http://localhost:8080/questions
```

### 2. Listar Questões
```
GET http://localhost:8080/questions
```

### 3. Buscar Questão por ID
```
GET http://localhost:8080/questions/1?include=question-options
```

### 4. Buscar Questões por IDs
```
POST http://localhost:8080/questions/by-ids
```

### 5. Criar e Listar uma Lista de Questões
```
POST http://localhost:8080/question-sets
GET http://localhost:8080/question-sets
```

### 6. Consultar Questões e IDs da Lista
```
GET http://localhost:8080/question-sets/1/questions
GET http://localhost:8080/question-sets/1/questions?fields=id
```

### 7. Enviar uma Submissão (Autenticado)
```
POST http://localhost:8080/submissions
```

### 8. Consultar Submissões (Autenticado)
```
GET http://localhost:8080/submissions
```

---

## 💡 Dicas Importantes

1. **Includes:** Use `?include=question-options,user,subject,source` para trazer dados relacionados
2. **Paginação:** O máximo de itens por página é 100
3. **Ordenação:** Use `?orderBy=id asc` ou `?orderBy=created_at desc`
4. **Filtros:** Use query params como `?subject_id=1` ou `?user_id=1`
5. **Array de IDs:** Quando buscar múltiplos registros, use POST com array de IDs
6. **Respostas em batch:** Pode criar múltiplas questões em uma única requisição
7. **IA:** As features de IA funcionam de forma assíncrona, não espere resposta imediata

---

**Última atualização:** 17 de abril de 2026
