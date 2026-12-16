const described = (value) => (value ? { description: value } : undefined);

module.exports = (input, eventDescription, dynamicData, events) => ({
  policyNumber: input.policyNumber,
  idEnvio: input.idEnvio,
  financialPlansEntity: described(input.frecuencia),
  currency: described(input.moneda),
  productEntity: described(input.producto),
  eventEntity: { description: eventDescription, dynamicData },
  eventAppliedEntities: events,
  riskUnitEntities: [
    {
      insuranceObjectEntities: [
        { insuranceObjectNumber: '1', coverageEntities: [], participationEntities: [] },
      ],
      plansEntity: described(input.plan),
      riskUnitNumber: '1',
    },
  ],
  participationEntities: [],
});
