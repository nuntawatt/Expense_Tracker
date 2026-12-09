from app.services.parsers.slips.common import CommonSlipParser


class MakeParser(CommonSlipParser):
    provider = "MAKE"
    bank = 'KASIKORNBANK'
