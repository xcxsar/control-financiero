-- Seed inicial de cuentas para Control Financiero
-- Contraseña de prueba para todas las cuentas: Password123!
-- Hash bcrypt (coste 12): $2b$12$PEizbOXrjE8LHclD/RRJiuKQvZRqdY.iLxrYki9Z5lAJOWmlgAUfe

INSERT INTO usuarios (numero_socio, nombre_completo, correo, password_hash, rol, cuota_mensual_base, activo) VALUES
(NULL,   'César David Beltrán Loredo',   'cesar.beltran@controlfinanciero.local',   '$2b$12$PEizbOXrjE8LHclD/RRJiuKQvZRqdY.iLxrYki9Z5lAJOWmlgAUfe', 'ADMIN',   0.00,   TRUE),
('0001', 'Paola García Félix',           'paola.garcia@controlfinanciero.local',    '$2b$12$PEizbOXrjE8LHclD/RRJiuKQvZRqdY.iLxrYki9Z5lAJOWmlgAUfe', 'MIEMBRO', 650.00, TRUE),
('0002', 'Omar Del Angel Villa',         'omar.delangel@controlfinanciero.local',   '$2b$12$PEizbOXrjE8LHclD/RRJiuKQvZRqdY.iLxrYki9Z5lAJOWmlgAUfe', 'MIEMBRO', 650.00, TRUE),
('0003', 'Raymundo Sánchez Alcalde',     'raymundo.sanchez@controlfinanciero.local','$2b$12$PEizbOXrjE8LHclD/RRJiuKQvZRqdY.iLxrYki9Z5lAJOWmlgAUfe', 'MIEMBRO', 650.00, TRUE),
('0004', 'Tomas Cázarez Corrales',       'tomas.cazarez@controlfinanciero.local',   '$2b$12$PEizbOXrjE8LHclD/RRJiuKQvZRqdY.iLxrYki9Z5lAJOWmlgAUfe', 'MIEMBRO', 650.00, TRUE),
('0005', 'Emmanuel Santos Luna',         'emmanuel.santos@controlfinanciero.local', '$2b$12$PEizbOXrjE8LHclD/RRJiuKQvZRqdY.iLxrYki9Z5lAJOWmlgAUfe', 'MIEMBRO', 500.00, TRUE),
('0006', 'Mariana Bernal Gaxiola',       'mariana.bernal@controlfinanciero.local',  '$2b$12$PEizbOXrjE8LHclD/RRJiuKQvZRqdY.iLxrYki9Z5lAJOWmlgAUfe', 'MIEMBRO', 650.00, TRUE),
('0007', 'Noe Nicolas Luque Graciano',   'noe.luque@controlfinanciero.local',       '$2b$12$PEizbOXrjE8LHclD/RRJiuKQvZRqdY.iLxrYki9Z5lAJOWmlgAUfe', 'MIEMBRO', 650.00, TRUE),
('0008', 'Rosa Sarahí López Domínguez',  'rosa.lopez@controlfinanciero.local',      '$2b$12$PEizbOXrjE8LHclD/RRJiuKQvZRqdY.iLxrYki9Z5lAJOWmlgAUfe', 'MIEMBRO', 500.00, TRUE)
ON CONFLICT (correo) DO UPDATE SET
    numero_socio       = EXCLUDED.numero_socio,
    nombre_completo    = EXCLUDED.nombre_completo,
    password_hash      = EXCLUDED.password_hash,
    rol                = EXCLUDED.rol,
    cuota_mensual_base = EXCLUDED.cuota_mensual_base,
    activo             = EXCLUDED.activo;
