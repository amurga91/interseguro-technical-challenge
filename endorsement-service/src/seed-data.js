const field = (label, sourceField, defaultValue = null) => ({
  label,
  sourceField,
  defaultValue,
  required: defaultValue === null,
});

module.exports = {
  product: 'Rumbo',
  endorsementType: 'CambioFrecuencia',
  version: 1,
  active: true,
  eventDescription: 'SolicitarEndoso',
  requiredInputs: ['policyNumber', 'idEnvio', 'frecuencia', 'plan', 'moneda'],
  fields: [
    field('ProductosVida', 'producto'),
    field('NombreUsuario', 'usuario'),
    field('NumeroPolizaEndoso', 'policyNumber'),
    field('TipoEndosoPol', null, 'Endoso Simple'),
    field('ResponsableAtencion', null, 'SAC'),
    field('EndosoModifPrima', null, 'Si'),
    field('InicioVigenciaEndoso', null, 'Default'),
    field('TipoVigenciaEndoso', null, ''),
    field('EndososSimplesSACRumbo', null, 'TES008'),
    field('FechaSolicitud', 'fechaSolicitud'),
    field('FechaCliente', 'fechaCliente'),
    field('FechaEfectiva', 'fechaEfectiva'),
  ].map((item, index) => ({ ...item, position: index + 1 })),
  events: [
    { description: 'SolicitarEndoso', orderEvent: 1 },
    { description: 'AprobarEndoso', orderEvent: 2 },
  ],
};
