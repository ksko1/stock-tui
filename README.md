# 국내 주식 포트폴리오 (Bubble Tea TUI)

HTML이나 브라우저 없이 **100% Go 코드(Bubble Tea + Lipgloss)**만으로 만든 터미널 기반 국내 주식 포트폴리오 대시보드입니다.

## 설치 및 실행 방법

```powershell
# 바로 설치해서 실행하기
go install github.com/ksko1/stock-tui@v0.1.0
stock-tui

# 또는 소스에서 실행하기
cd D:\ksko\workspace\go\stock-tui
go run .
```

## 단축키 안내

- `↑` / `↓` 또는 `j` / `k`: 보유 종목 행 이동
- `a`: 새 보유 주식 등록
- `e`: 선택한 주식 수량/평균 매수가 수정
- `d`: 선택한 주식 삭제
- `r`: 현재가 새로고침
- `q`: 종료

## 테스트 실행

```powershell
go test -v ./...
```
