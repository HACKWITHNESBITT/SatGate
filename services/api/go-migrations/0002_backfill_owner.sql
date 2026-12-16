-- Preserve ownership of the pre-JWT development demo form.
UPDATE forms
SET owner_id = 'demo-user'
WHERE id = 'demo-form'
  AND owner_id IS NULL;
