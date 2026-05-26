# API Endpoints — Request & Response

ПЕРЕД ЭНДПОИНТАМИ ВЕЗДЕ /api/v1/

---
### 🔐 Auth
**POST /auth/register** ✅
```json
// req
{
"email": "user@mail.com",
"username": "maksos",
"password": "secret123",
"city": "Moscow",
"gym": "WorldClass",
"days_a_week": 3; // Сколько раз в неделю готовы заниматься
"experience": 6; // Опыт в зале в месяцах
"weight": 70,
"height": 180,
"goal": "mass",
"constraints": "knees",
"contact": "@maksos_tg",
"avatar_url": "https://example.com",
"age": 25,
"sex": "male",
activity_level: 2, // от 1 до 10
}
// res 201
{ "uid": 42 }
```
**POST /auth/login** ✅
```json
// req
{
"email": "user@mail.com",   // или username
"password": "secret123"
}
// res 200
{ "access_token": "eyJ..." }
// + Set-Cookie: refresh_token=...; HttpOnly; Secure
```
**POST /auth/logout** ✅
```json
// req
{ "refresh_token": "tok..." }
// res 200
{}
```
**POST /auth/refresh** ⚠️ 
*(В коде реализован как `GET /auth/user/refresh`. Cookie отправляется браузером автоматически, тело запроса не требуется.)*
```json
// req
// Cookie: refresh_token=tok...
// res 200
{ "access_token": "eyJ..." }
// + Set-Cookie: refresh_token=...; HttpOnly; Secure (новый)
```
**DELETE /auth/user/delete** ✅ *(Добавлено в бэкенд, в исходной доке отсутствовало)*
---
### 👤 Profile
**GET /profile/me** ✅ `🔒`
```json
// res 200
{
"id": 42,
"username": "maksos",
"city": "Moscow",
"gym": "WorldClass",
"goal": "mass",
"constraints": "knees",
"contact": "@maksos_tg",
"avatar_url": "https://...",
"streak": 7
}
```
**PATCH /profile/me** ✅ `🔒`
```json
// req (все поля опциональны)
{
"city": "SPb",
"gym": "FitnessPark",
"goal": "cut"
}
// res 200
{ "updated": true }
```
---
## 📋 Templates (План)
### POST /templates ✅
**Request:**
```json
{
"title": "Тренировка A",
"exercises": [
{
"exercise_id": 1,
"order": 1,
"sets": [
{ "reps": 8, "weight": 80.0, "order": 1 },
{ "reps": 8, "weight": 80.0, "order": 2 }
]
}
]
}
```
**Response `201`:**
```json
{ "id": 42 }
```
---
### GET /templates ✅
**Response `200`:**
```json
{
"templates": [
{ "id": 1, "title": "Тренировка A", "created_at": "2026-05-09T10:00:00Z" },
{ "id": 2, "title": "Тренировка B", "created_at": "2026-05-08T10:00:00Z" }
]
}
```
---
### GET /templates/:id ✅
**Response `200`:**
```json
{
"id": 1,
"title": "Тренировка A",
"created_at": "2026-05-09T10:00:00Z",
"exercises": [
{
"id": 10,
"exercise_id": 1,
"name": "Жим лёжа",
"order": 1,
"sets": [
{ "id": 100, "reps": 8, "weight": 80.0, "order": 1 },
{ "id": 101, "reps": 8, "weight": 80.0, "order": 2 }
]
}
]
}
```
---
### PATCH /templates/:id 
**Request:**
```json
{ "title": "Тренировка A (обновлённая)" }
```
**Response `200`:** no body
---
### DELETE /templates/:id ✅
**Response `204`:** no body
---
### POST /templates/:id/exercises ✅
**Request:**
```json
{ "exercise_id": 1, "order": 1 }
```
**Response `201`:**
```json
{ "id": 11 }
```
---
### POST /templates/exercises/:exercise_id/sets ✅
**Request:**
```json
{ "reps": 8, "weight": 80.0, "order": 1 }
```
**Response `201`:**
```json
{ "id": 100 }
```
---
## Workouts (Факт)
### POST /workouts ✅
**Request:**
```json
{ "title": "Тренировка без плана" }
```
**Response `201`:**
```json
{ "id": 99 }
```
---
### POST /workouts/from-template/:id ⏳
**Request:** no body
**Response `201`:**
```json
{ "id": 100 }
```
---
### GET /workouts ✅
**Response `200`:**
```json
{
"workouts": [
{
"id": 100,
"title": "Тренировка A",
"template_id": 1,
"finished_at": "2026-05-09T11:30:00Z",
"created_at": "2026-05-09T10:00:00Z"
},
{
"id": 99,
"title": "Тренировка без плана",
"finished_at": null,
"created_at": "2026-05-08T10:00:00Z"
}
]
}
```
---
### GET /workouts/:id ✅
**Response `200`:**
```json
{
"id": 100,
"title": "Тренировка A",
"template_id": 1,
"started_at": "2026-05-09T10:00:00Z",
"finished_at": "2026-05-09T11:30:00Z",
"created_at": "2026-05-09T10:00:00Z",
"exercises": [
{
"id": 10,
"exercise_id": 1,
"name": "Жим лёжа",
"order": 1,
"sets": [
{ "id": 200, "reps": 8, "weight": 80.0, "order": 1, "is_completed": true },
{ "id": 201, "reps": 8, "weight": 80.0, "order": 2, "is_completed": false }
]
}
]
}
```
---
### POST /workouts/:id/exercises ✅
**Request:**
```json
{ "exercise_id": 2, "order": 2 }
```
**Response `201`:**
```json
{ "id": 11 }
```
---
### DELETE /workouts/:id/exercises/:exercise_id ⏳
**Response `204`:** no body
---
### POST /workouts/exercises/:exercise_id/sets ⚠️
принимает `workout_exercise_id`)*

**Request:**
```json
{ "reps": 10, "weight": 60.0, "order": 1 }
```
**Response `201`:**
```json
{ "id": 202 }
```
---
### PATCH /workouts/sets/:set_id ⚠️
**Request:**
```json
{ "weight": 82.5, "is_completed": true }
```
**Response `200`:** no body
---
### DELETE /workouts/sets/:set_id ⚠️
**Response `204`:** no body
---
### POST /workouts/:id/finish ⚠️
**Request:** no body
**Response `200`:** no body
---
### POST /workouts/:id/repeat ⏳
**Request:** no body
**Response `201`:**
```json
{ "id": 101 }
```
---
### DELETE /workouts/:id ✅
**Response `204`:** no body
---
### 📖 Exercises
**GET /exercises** ✅
```json
// res 200
{
"exercises": [
{
"id": 1,
"name": "Жим лёжа",
"muscle_group": "chest",
"gif_url": "https://..."
}
]
}
```

---
### GET /nutrition/logs ✅
```json
{
  "before": "2026-05-01T00:00:00Z",
  "after": "2026-05-15T00:00:00Z"
}
```
// TODO: in query params
---

---
### POST /nutrition/save ✅
```json
{
  "calories": 2500,
  "protein": 180,
  "fats": 70,
  "carbs": 280
}
```
---

---
### POST /nutrition/change ✅
```json
{
  "calories": 2500,
  "protein": 180,
  "fats": 70,
  "carbs": 280 // опционально, в req можно просто отправить каллории или только жиры
}
```
---


>  `refresh_token` хранится в `HttpOnly` cookie. Фронтенд **не имеет к нему доступа**, браузер отправляет его автоматически при `credentials: 'include'`.
> Пути `/workouts/sets/...` и `/workouts/exercises/...` в коде вынесены на уровень выше `/workouts/:id/...` для упрощения парсинга параметров. Учитывайте это при настройке API-клиента.
> Подвести все эндпоинты к:
> `POST - новая запись`  
`PUT - перезапись по ID` 
`PATH - обновление по ID но не всей строчки а только того что обновилось`

ВСЕ ЧТО РЕАЛИЗОВАНО НА WORKOUTS НАПИСАНО НО НЕ ПРОТЕСТИРОВАНО
