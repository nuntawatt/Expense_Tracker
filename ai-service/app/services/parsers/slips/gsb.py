from app.services.parsers.slips.common import CommonSlipParser


class GSBParser(CommonSlipParser):
    provider = "GSB"
    bank = 'GSB'
