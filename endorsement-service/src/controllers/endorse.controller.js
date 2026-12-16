module.exports = (translateService) => ({
  translate: (request) => translateService.translate(request.payload),
});
