import type { Metadata } from "next";
import { Clause, ContactText, Items, LegalPage } from "../components/legal";

export const metadata: Metadata = {
  title: "환불 규정 — 이지프렙 (easyPreparation)",
};

export default function RefundPage() {
  return (
    <LegalPage title="환불 규정">
      <p>
        easyPreparation Pro 이용권의 청약철회와 환불 기준입니다. Free 플랜은
        결제 없이 기간 제한 없이 쓸 수 있으므로, 결제 전에 Free 로 충분히 써 보시기
        바랍니다.
      </p>

      <Clause title="1. 결제 후 7일 이내 — 전액 환불">
        <p>
          결제일로부터 7일 이내에 요청하면 이용 여부와 관계없이 결제 금액 전액을
          환불합니다(전자상거래 등에서의 소비자보호에 관한 법률 제17조). 환불이 끝나면
          해당 라이선스는 바로 Free 플랜으로 바뀝니다.
        </p>
      </Clause>

      <Clause title="2. 결제 후 7일이 지난 경우">
        <Items
          items={[
            "12개월 이용권: 환불하지 않으며, 만료일까지 Pro 기능을 그대로 쓸 수 있습니다.",
            "월 이용권(자동결제): 해지하면 다음 결제부터 청구되지 않고, 이미 결제한 기간이 끝날 때까지 쓸 수 있습니다. 해지는 언제든 할 수 있습니다.",
          ]}
        />
      </Clause>

      <Clause title="3. 연장 결제를 환불하는 경우">
        <p>
          만료 전에 연장한 결제를 7일 이내에 환불하면, 라이선스의 만료일을 연장 전
          만료일로 되돌려 드립니다. 이 경우 아래 문의처로 연락해 주세요.
        </p>
      </Clause>

      <Clause title="4. 서비스 문제로 쓸 수 없는 경우">
        <p>
          판매자 쪽 결함으로 Pro 기능을 정상적으로 쓸 수 없고 7일 이내에 고치지
          못하면, 7일이 지났더라도 남은 기간만큼 날짜 비율로 계산해 환불합니다.
        </p>
      </Clause>

      <Clause title="5. 환불 요청 방법">
        <Items
          items={[
            <>
              문의처: <ContactText />
            </>,
            "보낼 내용: 라이선스 키 또는 앱의 기기 ID, 결제일, 환불 사유",
            "요청을 받은 날부터 3영업일 안에 처리합니다. 카드 결제 취소가 실제로 반영되는 시점은 카드사에 따라 3~7영업일이 걸릴 수 있습니다.",
          ]}
        />
      </Clause>
    </LegalPage>
  );
}
