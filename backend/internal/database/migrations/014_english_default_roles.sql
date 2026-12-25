-- +goose Up
UPDATE pressdesk.roles SET name='Administrator', version=version+1
 WHERE name='Администратор' AND NOT EXISTS (SELECT 1 FROM pressdesk.roles WHERE lower(name)=lower('Administrator'));
UPDATE pressdesk.roles SET name='Operator', version=version+1
 WHERE name='Оператор' AND NOT EXISTS (SELECT 1 FROM pressdesk.roles WHERE lower(name)=lower('Operator'));
UPDATE pressdesk.roles SET name='Editor', version=version+1
 WHERE name='Редактор' AND NOT EXISTS (SELECT 1 FROM pressdesk.roles WHERE lower(name)=lower('Editor'));
UPDATE pressdesk.roles SET name='Viewer', version=version+1
 WHERE name='Наблюдатель' AND NOT EXISTS (SELECT 1 FROM pressdesk.roles WHERE lower(name)=lower('Viewer'));

-- +goose Down
UPDATE pressdesk.roles SET name='Администратор', version=version+1
 WHERE name='Administrator' AND NOT EXISTS (SELECT 1 FROM pressdesk.roles WHERE lower(name)=lower('Администратор'));
UPDATE pressdesk.roles SET name='Оператор', version=version+1
 WHERE name='Operator' AND NOT EXISTS (SELECT 1 FROM pressdesk.roles WHERE lower(name)=lower('Оператор'));
UPDATE pressdesk.roles SET name='Редактор', version=version+1
 WHERE name='Editor' AND NOT EXISTS (SELECT 1 FROM pressdesk.roles WHERE lower(name)=lower('Редактор'));
UPDATE pressdesk.roles SET name='Наблюдатель', version=version+1
 WHERE name='Viewer' AND NOT EXISTS (SELECT 1 FROM pressdesk.roles WHERE lower(name)=lower('Наблюдатель'));
