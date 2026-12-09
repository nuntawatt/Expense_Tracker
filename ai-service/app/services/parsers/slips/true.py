from app.services.parsers.slips.common import CommonSlipParser


class TrueMoneyParser(CommonSlipParser):
    provider = "TRUEMONEY"
    bank = None
