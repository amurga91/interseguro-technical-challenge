-- Plantilla de demostración: agrega un tipo de endoso solo con datos.
BEGIN;
WITH t AS (
  INSERT INTO template (product, "endorsementType", version, active, "eventDescription", "requiredInputs")
  VALUES ('Rumbo', 'CambioMoneda', 1, true, 'SolicitarEndoso', '["policyNumber","idEnvio","moneda","plan"]')
  RETURNING id
), f AS (
  INSERT INTO template_field (label, "sourceField", "defaultValue", required, position, "templateId")
  SELECT v.label, v.source, v.def, v.req, v.pos, t.id
  FROM t, (VALUES
    ('NumeroPolizaEndoso', 'policyNumber', NULL, true, 1),
    ('NuevaMoneda', 'moneda', NULL, true, 2),
    ('ResponsableAtencion', NULL, 'SAC', false, 3)
  ) AS v(label, source, def, req, pos)
)
INSERT INTO template_event (description, "orderEvent", "templateId")
SELECT v.d, v.o, t.id
FROM t, (VALUES ('SolicitarEndoso', 1), ('AprobarEndoso', 2)) AS v(d, o);
COMMIT;
