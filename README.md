# API

## `POST /api/v1/companies/search`

Служебные маршруты: `GET /tech/state`, `GET /tech/info`.

### Запрос

```json
{
  "okveds": ["21", "62", "63"],
  "filters": {
    "revenue": { "min": 120, "max": 800 },
    "profitGrowth": { "min": 10 },
    "revenueGrowth": { "min": 10 },
    "ecgScore": { "min": 50, "max": 100 },
    "publicCapitalParticipant": true
  },
  "limit": 20,
  "excludeNeedsReview": false
}
```

| Поле | Тип | Описание |
|---|---|---|
| `okveds` | string[] | Обязательные коды ОКВЭД. Результаты объединяются, дубли удаляются по ID |
| `filters` | object | Условия отбора. Все поля необязательные |
| `filters.revenue.min/max` | number | Минимальная и максимальная выручка, млн руб. |
| `filters.profitGrowth.min` | number | Минимальный рост прибыли, % |
| `filters.revenueGrowth.min` | number | Минимальный рост выручки, % |
| `filters.ecgScore.min/max` | number | Диапазон баллов ЭКГ |
| `filters.publicCapitalParticipant` | boolean | `true` — участие в реестре АНО «Общественный капитал» |
| `limit` | int | Количество крупнейших компаний для проверки отчётности. `0` — 20 |
| `excludeNeedsReview` | bool | Исключать компании, по которым не удалось проверить необходимые для фильтрации показатели |

Все фильтры, кроме `okveds`, необязательные. Непереданное поле или `null`
означает отсутствие соответствующего ограничения.

`limit` ограничивает количество компаний (после сортировки по выручке), для
которых проверяется отчётность. Компании, не прошедшие фильтры, не заменяются
следующими компаниями из поиска.

### Ответ `200 OK`

```json
{
  "summary": {
    "foundByOkved": 150,
    "checked": 42,
    "matched": 35,
    "excluded": 5,
    "needsReview": 2
  },
  "items": [
    {
      "companyId": 4583225,
      "inn": "7700000000",
      "name": "АО \"Р-ФАРМ\"",
      "okved": "21.20.1",
      "region": "МОСКВА",
      "url": "https://bo.nalog.gov.ru/organizations-card/4583225",
      "sources": [
        {
          "id": "girbo",
          "url": "https://bo.nalog.gov.ru/organizations-card/4583225"
        },
        {
          "id": "ecg_registry",
          "url": "https://xn----etbbhpfd3axw8i.xn--p1ai/companies/7700000000"
        },
        {
          "id": "public_capital_registry",
          "url": "https://ano-capital.ru/registry/205"
        }
      ],
      "revenue": {
        "value": 168196.1,
        "sources": ["girbo"],
        "year": 2025
      },
      "revenueGrowth": {
        "value": 14.1,
        "sources": ["girbo"],
        "years": [2024, 2025]
      },
      "profit": {
        "value": 13253.2,
        "sources": ["girbo"],
        "year": 2025
      },
      "profitGrowth": {
        "value": 26.6,
        "sources": ["girbo"],
        "years": [2024, 2025]
      },
      "ecg": {
        "value": 67,
        "sources": ["ecg_registry"]
      },
      "publicCapitalParticipant": {
        "value": true,
        "sources": ["public_capital_registry"]
      },
      "needsReview": false
    }
  ]
}
```

Источники описаны единообразно:

- `sources` на уровне компании — массив объектов `{ id, url }`;
- у каждого показателя `sources` — всегда массив идентификаторов из этого
  массива (даже если источник один);
- URL источника не дублируется в каждом показателе;
- ссылки ведут на конкретную карточку компании/запись реестра; для
  неучастника в реестре общественного капитала ссылка ведёт на список реестра
  `https://ano-capital.ru/registry`.

`summary` всегда отражает проверку до применения `excludeNeedsReview`:

- `foundByOkved` — найдено компаний по ОКВЭД;
- `checked` — компаний, для которых выполнена проверка;
- `matched` — прошло все фильтры (без неопределённых проверок);
- `excluded` — не прошло фильтры по найденным значениям;
- `needsReview` — не удалось проверить хотя бы один необходимый показатель.

`checked = matched + excluded + needsReview`. Если компания не прошла один
фильтр по известному значению и одновременно не смогла проверить другой, она
считается `excluded`.

`needsReview` у компании выставляется в `true`, только если не удалось получить
или рассчитать показатель, необходимый для переданного фильтра. Отсутствие
необязательного для фильтра показателя не делает компанию `needsReview`.

Структура показателей:

- `value` — значение или `null`;
- `sources` — всегда массив идентификаторов источников из `sources`
  на уровне компании;
- `year` — год отчётности для прямых показателей;
- `years` — два года расчёта для `revenueGrowth` и `profitGrowth`:
  `[предыдущий, текущий]`;
- `error` — причина отсутствия значения: `data_not_found`,
  `insufficient_historical_data`, `source_unavailable`.

Поведение `excludeNeedsReview`:

| Ситуация | `false` | `true` |
|---|---|---|
| Прошла все фильтры | Включаем | Включаем |
| Не прошла фильтр | Исключаем | Исключаем |
| Не удалось проверить фильтр | Включаем с `needsReview: true` | Исключаем |

### Ошибка `400 Bad Request`

```json
{
  "error": "укажите хотя бы один код в okveds"
}
```

Ошибка внешнего источника или внутренняя ошибка возвращается как `500`:

```json
{
  "error": "..."
}
```
