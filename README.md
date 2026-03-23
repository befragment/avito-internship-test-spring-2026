[![Review Assignment Due Date](https://classroom.github.com/assets/deadline-readme-button-22041afd0340ce965d47ae6ef1cefeee28c7c493a6346c4f15d667ab976d596c.svg)](https://classroom.github.com/a/xR-tWBKa)

[![Lint](https://github.com/avito-internships/test-backend-1-befragment/actions/workflows/lint.yml/badge.svg)](https://github.com/avito-internships/test-backend-1-befragment/actions/workflows/lint.yml)
[![Build](https://github.com/avito-internships/test-backend-1-befragment/actions/workflows/build.yml/badge.svg)](https://github.com/avito-internships/test-backend-1-befragment/actions/workflows/build.yml)
[![Test](https://github.com/avito-internships/test-backend-1-befragment/actions/workflows/test.yml/badge.svg)](https://github.com/avito-internships/test-backend-1-befragment/actions/workflows/test.yml)

### Выбор слотов

- Слоты хранятся в базе данных как отдельные сущности со стабильными UUID, так как бронирование выполняется по slotId.

- Основной подход — предгенерация слотов на ближайшие 7 дней на основе расписания переговорки. Это решение выбрано потому, что по условию задания 99.9% запросов на просмотр доступных слотов приходятся именно на ближайшие 7 дней. Такой подход позволяет ускорить самый нагруженный сценарий — получение списка доступных слотов по переговорке и дате.

- Для редких запросов на более дальние даты используется ленивая догенерация: если пользователь запрашивает слоты вне текущего окна, система достраивает их на нужную дату по существующему расписанию и сохраняет в базе данных.

- Дополнительно фоновая задача периодически поддерживает окно актуальным и достраивает недостающие слоты, не создавая дубликаты.

### `/dummylogin`

Для обязательной части авторизации /dummyLogin использованы два фиксированных пользователя (admin и user), представленные стабильными UUID в JWT. Хранение этих пользователей в БД не требуется, поскольку /dummyLogin предназначен только для тестовой авторизации. Таблица users необходима только для дополнительного задания /register и /login.

### Создание расписания 

В доменную логику было внесено правило, что расписание является невалидным, если в нем не указаны его дни
