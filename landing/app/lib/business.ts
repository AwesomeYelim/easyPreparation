// 사업자 정보 — 공개 저장소라 값은 코드에 두지 않고 Vercel 환경 변수로 넣는다.
// (Vercel → Project Settings → Environment Variables, 넣은 뒤 다시 배포해야 반영)
// 빈 값은 화면에 나오지 않는다.

export const BUSINESS = {
  name: process.env.NEXT_PUBLIC_BIZ_NAME ?? "", // 상호
  owner: process.env.NEXT_PUBLIC_BIZ_OWNER ?? "", // 대표자
  regNo: process.env.NEXT_PUBLIC_BIZ_REG_NO ?? "", // 사업자등록번호
  mailOrderNo: process.env.NEXT_PUBLIC_BIZ_MAIL_ORDER_NO ?? "", // 통신판매업 신고번호
  address: process.env.NEXT_PUBLIC_BIZ_ADDRESS ?? "", // 사업장 주소
  phone: process.env.NEXT_PUBLIC_BIZ_PHONE ?? "", // 전화
  email: process.env.NEXT_PUBLIC_BIZ_EMAIL ?? "", // 문의·환불 이메일
};

export const BUSINESS_LINES: [string, string][] = (
  [
    ["상호", BUSINESS.name],
    ["대표자", BUSINESS.owner],
    ["사업자등록번호", BUSINESS.regNo],
    ["통신판매업 신고번호", BUSINESS.mailOrderNo],
    ["주소", BUSINESS.address],
    ["전화", BUSINESS.phone],
    ["이메일", BUSINESS.email],
  ] as [string, string][]
).filter(([, v]) => v !== "");

// 약관·정책 문서 시행일
export const POLICY_DATE = "2027년 1월 1일";
