# API

## `POST /api/v1/companies/search`

Служебные маршруты: `GET /tech/state`, `GET /tech/info`.

### Запрос

```json
{
  "okveds": ["21", "62", "63"],
  "filters": {
    "revenue": { "min": 120, "max": 800 },
    "profit_growth": { "min": 10 },
    "revenue_growth": { "min": 10 },
    "ecg_score": { "min": 50, "max": 100 },
    "public_capital_participant": true
  },
  "limit": 20,
  "exclude_needs_review": false
}
```

| Поле | Тип | Описание |
|---|---|---|
| `okveds` | string[] | Обязательные коды ОКВЭД. Результаты объединяются, дубли удаляются по ID |
| `filters` | object | Условия отбора. Все поля необязательные |
| `filters.revenue.min/max` | number | Минимальная и максимальная выручка, млн руб. |
| `filters.profit_growth.min` | number | Минимальный рост прибыли, % |
| `filters.revenue_growth.min` | number | Минимальный рост выручки, % |
| `filters.ecg_score.min/max` | number | Диапазон баллов ЭКГ |
| `filters.public_capital_participant` | boolean | `true` — участие в реестре АНО «Общественный капитал» |
| `limit` | int | Количество крупнейших компаний для проверки отчётности. `0` — 20 |
| `exclude_needs_review` | bool | Исключать компании, по которым не удалось проверить необходимые для фильтрации показатели |

Все фильтры, кроме `okveds`, необязательные. Непереданное поле или `null`
означает отсутствие соответствующего ограничения.

`limit` ограничивает количество компаний (после сортировки по выручке), для
которых проверяется отчётность. Компании, не прошедшие фильтры, не заменяются
следующими компаниями из поиска.

### Ответ `200 OK`

```json
{
  "summary": {
    "found_by_okved": 150,
    "checked": 42,
    "matched": 35,
    "excluded": 5,
    "needs_review": 2
  },
  "items": [
    {
      "company_id": 4583225,
      "inn": "7700000000",
      "name": "АО \"Р-ФАРМ\"",
      "okved": "21.20.1",
      "region": "МОСКВА",
      "source": {
        "type": "external",
        "name": "ГИР БО",
        "url": "https://bo.nalog.gov.ru/organizations-card/4583225"
      },
      "revenue": {
        "value": 168196.1,
        "year": 2025,
        "source": {
          "type": "external",
          "name": "ГИР БО",
          "url": "https://bo.nalog.gov.ru/organizations-card/4583225"
        }
      },
      "revenue_growth": {
        "value": 14.1,
        "from_year": 2024,
        "to_year": 2025,
        "source": {
          "type": "external",
          "name": "ГИР БО",
          "url": "https://bo.nalog.gov.ru/organizations-card/4583225"
        }
      },
      "profit": {
        "value": 13253.2,
        "year": 2025,
        "source": {
          "type": "external",
          "name": "ГИР БО",
          "url": "https://bo.nalog.gov.ru/organizations-card/4583225"
        }
      },
      "profit_growth": {
        "value": 26.6,
        "from_year": 2024,
        "to_year": 2025,
        "source": {
          "type": "external",
          "name": "ГИР БО",
          "url": "https://bo.nalog.gov.ru/organizations-card/4583225"
        }
      },
      "ecg": {
        "value": 67,
        "source": {
          "type": "external",
          "name": "ЭКГ-рейтинг",
          "url": "https://xn----etbbhpfd3axw8i.xn--p1ai/companies/7700000000"
        }
      },
      "public_capital_participant": {
        "value": true,
        "source": {
          "type": "external",
          "name": "Реестр публичного капитала",
          "url": "https://ano-capital.ru/registry/205"
        }
      },
      "needs_review": false
    }
  ]
}
```

Источники описаны единообразно:

- `source` компании и каждого показателя — объект `{ type, name, url }`;
- `type` — тип источника (`external` для внешних источников);
- `name` — человекочитаемое название источника;
- `url` — ссылка на конкретную карточку компании/запись реестра; для
  внутренних источников поле может отсутствовать; для неучастника в реестре
  общественного капитала ссылка ведёт на список реестра
  `https://ano-capital.ru/registry`.

`summary` всегда отражает проверку до применения `exclude_needs_review`:

- `found_by_okved` — найдено компаний по ОКВЭД;
- `checked` — компаний, для которых выполнена проверка;
- `matched` — прошло все фильтры (без неопределённых проверок);
- `excluded` — не прошло фильтры по найденным значениям;
- `needs_review` — не удалось проверить хотя бы один необходимый показатель.

`checked = matched + excluded + needs_review`. Если компания не прошла один
фильтр по известному значению и одновременно не смогла проверить другой, она
считается `excluded`.

`needs_review` у компании выставляется в `true`, только если не удалось получить
или рассчитать показатель, необходимый для переданного фильтра. Отсутствие
необязательного для фильтра показателя не делает компанию `needs_review`.

Структура показателей:

- `value` — значение или `null`;
- `source` — объект `{ type, name, url }` с источником значения;
- `year` — год отчётности для прямых показателей;
- `from_year` и `to_year` — годы расчёта для `revenue_growth` и `profit_growth`;
- `error` — причина отсутствия значения: `data_not_found`,
  `insufficient_historical_data`, `source_unavailable`.

Поведение `exclude_needs_review`:

| Ситуация | `false` | `true` |
|---|---|---|
| Прошла все фильтры | Включаем | Включаем |
| Не прошла фильтр | Исключаем | Исключаем |
| Не удалось проверить фильтр | Включаем с `needs_review: true` | Исключаем |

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
