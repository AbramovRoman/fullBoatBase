INSERT INTO boats (state_number, trailer_number, owner_full_name)
VALUES
    ('A123MM', 'ADMIN-1', 'Администратор яхт-клуба'),
    ('B456OP', 'TR-456', 'Иван Петров'),
    ('C789KT', 'TR-789', 'Анна Соколова')
ON CONFLICT (state_number) DO NOTHING;
