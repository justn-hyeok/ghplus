<p align="center">
  <a href="docs/assets/brand/ghplus.svg"><img src="docs/assets/brand/banner.svg" width="100%" alt="gh+ · ghplus"></a>
</p>

<h1 align="center">GitHub 계정은 두 개, 터미널은 하나.</h1>

<p align="center"><b>ghplus</b>는 GitHub CLI(<code>gh</code>)에 저장소별 계정 선택과 PR·CI 단축 명령을 더하는 래퍼입니다. Git 워크트리마다 프로필을 연결하면 <code>ghp</code>가 현재 폴더에 맞는 계정으로 실행됩니다.</p>

<p align="center">
  <a href="https://github.com/justn-hyeok/ghplus/releases/latest"><img alt="Release" src="https://img.shields.io/github/v/release/justn-hyeok/ghplus?color=9065d4"></a>
  <a href="https://github.com/justn-hyeok/ghplus/actions/workflows/ci.yml"><img alt="CI" src="https://github.com/justn-hyeok/ghplus/actions/workflows/ci.yml/badge.svg"></a>
  <a href="LICENSE"><img alt="MIT" src="https://img.shields.io/github/license/justn-hyeok/ghplus?color=77a849"></a>
</p>

<p align="center"><a href="https://justn-hyeok.github.io/ghplus/ko/#demo">데모 체험</a> · <a href="https://github.com/justn-hyeok/ghplus/blob/main/docs/assets/demos/ghplus.mp4">15초 영상 (MP4)</a> · <a href="#github-계정-관리-방식-비교">비교</a> · <a href="#설치">설치</a> · <a href="#첫-설정">빠른 시작</a> · <a href="#에이전트-작업-흐름">AI 에이전트</a> · <a href="docs/ko/guide.md">사용 가이드</a> · <a href="README.md">English</a></p>

[![garden에서 api로 이동하면 ghp whoami 결과가 personal(alice)에서 work(alice-dev)로 바뀝니다.](docs/assets/demos/profiles.gif)](https://github.com/justn-hyeok/ghplus/blob/main/docs/assets/demos/ghplus.mp4)

[GitHub 계정 여러 개 쓰기](https://justn-hyeok.github.io/ghplus/ko/github-cli-multiple-accounts/) · [PR 머지 조건 확인](https://justn-hyeok.github.io/ghplus/ko/github-pr-merge-checks/) · [GitHub Actions 실패 로그](https://justn-hyeok.github.io/ghplus/ko/github-actions-failed-logs/)

## 설치

```sh
brew install justn-hyeok/tap/ghplus
```

`ghplus`는 별도 실행 파일로 설치하고 기존 `gh`를 호출합니다. `gh extension install`은 필요하지 않습니다.

Homebrew로 설치하면 `ghplus`와 단축 명령 `ghp`를 모두 쓸 수 있습니다. 이미 `gh`에 로그인했다면 바로 설정하세요. 처음이라면 `gh auth login`부터 실행하세요.

[macOS·Linux 바이너리](https://github.com/justn-hyeok/ghplus/releases/latest) · [다운로드 검증](docs/ko/guide.md#바이너리-다운로드) · [소스에서 빌드](#소스에서-빌드)

## 첫 설정

`ghp profile list`가 비어 있으면 `ghp profile add NAME LOGIN`부터 실행하세요. 개인 저장소에서 아래 `alice`를 `gh`에 저장된 GitHub.com 로그인 이름으로 바꿔 주세요.

```sh
ghp profile add personal alice
ghp use personal
ghp whoami
```

로그인 이름을 생략하면 `profile add`는 현재 활성 계정을 씁니다. 이번에는 업무 저장소에서 `alice-dev`를 두 번째 계정의 로그인 이름으로 바꿔 실행하세요.

```sh
ghp profile add work alice-dev
ghp use work
ghp doctor
```

터미널 두 개를 열어 두고 각각 `ghp pr list`를 실행해 보세요. `gh auth switch`를 매번 실행할 필요 없이 각 폴더에 연결된 계정으로 PR을 조회합니다. 같은 저장소에서 만든 워크트리마다 다른 계정을 쓸 수도 있습니다.

> [!TIP]
> 계정이 여러 개라면 `ghp profile import --dry-run`으로 목록을 확인한 뒤 `ghp profile import`로 한꺼번에 등록하세요. 로그인 이름이 별칭이 됩니다. [프로필 관리](docs/ko/guide.md#프로필과-저장소-관리)

### 조직별 자동 선택

`ghp profile route acme work`를 한 번 실행하면 acme의 새 저장소도 work를 씁니다. `ghp profile route acme/sandbox personal`로 예외를 두세요. 직접 지정한 계정이 우선입니다. [규칙 확인과 해제](docs/ko/guide.md#조직과-저장소별-기본-계정)

## 잘못된 계정으로 글을 올리기 전에

개인 계정 `alice`로 작업하려는데 터미널이 아직 업무 저장소에 열려 있다면 어떻게 될까요? 명령 앞에 사용할 로그인 이름을 지정해 보세요.

```console
$ ghp --expect-login alice whoami --json
{"error":{"code":"LOGIN_MISMATCH","message":"GitHub login mismatch","retryable":false}}
```

글을 쓸 때도 `ghp --expect-login alice issue create`처럼 같은 옵션을 붙이세요. 로그인이 다르면 이슈를 만들기 전에 멈춥니다.

인증 정보는 GitHub CLI가 관리합니다. ghplus는 별칭과 로그인 이름을 로컬에 저장합니다. Git 작성자, SSH, `git push` 인증은 별도입니다. [계정 선택과 인증 범위](docs/ko/guide.md#동작-범위와-인증)

## GitHub 계정 관리 방식 비교

두 터미널에서 개인 계정과 회사 계정을 동시에 사용한다면, 한쪽에서 계정을 바꿀 때 다른 쪽에도 영향을 주는지가 중요합니다.

| 도구 | 계정 선택 방식 | 인증 정보 |
|---|---|---|
| [`gh auth switch`](https://cli.github.com/manual/gh_auth_switch) | 같은 설정을 쓰는 터미널에서 호스트의 활성 계정을 변경 | GitHub CLI의 로그인 저장소 |
| [gh-profile](https://github.com/gabe565/gh-profile) | `gh profile switch`로 프로필 전환, `--local-dir` 지원 | 프로젝트 문서에 따르면 보안 저장소 미지원. 현재 유지보수 종료 |
| [gh-multi-account](https://github.com/matthew-cline/gh-multi-account) | 환경 변수나 원격 저장소의 호스트·소유자·저장소 이름으로 선택 | `tokens.conf` 또는 환경 변수 |
| **ghplus** | `ghp use`로 체크아웃마다 연결. 같은 원격 저장소의 워크트리끼리도 구분 | `gh`에 저장된 로그인 재사용. 별도 토큰 파일 없음 |

`ghp`로 실행한 명령에만 적용됩니다. 기존 `gh`의 활성 계정, Git 커밋 작성자와 SSH 키는 그대로입니다.

## 단축 명령

기존 `gh` 명령은 어떻게 쓸까요? `gh pr list`를 `ghp pr list`로 실행하면 이 저장소에 연결한 계정으로 PR 목록을 봅니다. `ghp ready 42`를 실행하면 42번 PR의 리뷰와 CI 결과를 함께 확인할 수 있습니다.

| 궁금한 점 | 명령 |
| --- | --- |
| 이 저장소는 어떤 계정을 쓸까? | `ghp whoami` |
| Git 작성자가 계정과 일치할까? | `ghp doctor` |
| 이 PR에서 무엇이 달라졌을까? | `ghp pr 42 --review` |
| 머지를 막는 항목은 뭘까? | `ghp ready 42` |
| 현재 커밋의 전체 Actions 실행 결과는? | `ghp ci --head` |
| 어느 CI 단계가 실패했을까? | `ghp ci 123456 --summary` |
| 내가 열어 둔 PR은 어디 있을까? | `ghp mine` |

다른 명령은 `gh`로 전달됩니다. 원래 명령을 실행하려면 `ghp -- pr status`를, 한 번만 다른 프로필을 쓰려면 `ghp --profile work mine`을 사용하세요. [전체 단축 명령](docs/ko/guide.md#단축-명령)

## 에이전트 작업 흐름

### 출력이 얼마나 줄어들까?

합성 PR 검사 10개와 CI 작업 10개에서 각각 하나씩 실패시킨 결과입니다. ghplus의 기본 JSON과 축약 출력을 `o200k_base`로 비교했습니다.

| 명령 | 출력 토큰 | 내부 gh 실행 횟수 |
|---|---:|---:|
| `ghp pr 42 --compact` | 261 → 49 | 2 → 2 |
| `ghp ci 7 --summary` | 457 → 48 | 3 → 4 |

PR은 개별 검사와 리뷰를 생략합니다. CI는 성공한 작업을 빼고 실패 로그를 한 번 더 읽습니다. 실제 비용이나 속도는 측정하지 않았습니다. [벤치마크 재현 방법과 전체 결과](https://github.com/justn-hyeok/ghplus/blob/v0.4.0/docs/benchmarks.md)

### 리뷰와 CI 대기

```sh
ghp status --json                               # 계정, Git 작성자, PR, CI
ghp ready 42                                    # ready, blocked, unknown 중 하나
ghp ci 123456 --wait --timeout 1800 --summary   # 30분 안에 끝나면 JSON 하나, 아니면 종료 코드 124
```

`ready`는 머지를 실행하지 않습니다. 검사 결과나 리뷰 결정이 빠져 있으면 `ready: true`를 반환하지 않습니다. CI는 명령이 성공해도 `conclusion`을 확인하세요. 종료 코드 124는 `--timeout`에 지정한 초 안에 실행이 끝나지 않았다는 뜻입니다.

[머지 준비 상태와 리뷰 조회 한도, CI 대기 방법](docs/ko/guide.md#리뷰와-ci-대기)에서 각 명령의 결과를 해석하는 방법을 확인하세요.

### AI 에이전트로 설정하기

<details>
<summary>코딩 에이전트에 붙여 넣을 설정 요청문</summary>

아래 세 자리표시자를 바꿔 코딩 에이전트에 붙여 넣으세요. [에이전트 가이드](AGENTS.md)에 설치와 기존 프로필 확인, 계정 검증 절차가 있습니다.

```text
https://raw.githubusercontent.com/justn-hyeok/ghplus/main/AGENTS.md 문서를 읽고
<checkout-path>에 ghplus를 설정해 줘. 프로필은 <alias>, GitHub.com 로그인은
<username>이야. 다른 계정이 연결돼 있으면 바꾸기 전에 물어봐.
설정 후 ghplus whoami와 ghplus doctor로 확인해 줘.
```

</details>

이미 설정했다면 `ghp agent install`로 [에이전트 스킬](internal/agent/SKILL.md)을 설치하거나 `ghp schema`로 지원하는 명령을 확인하세요.

### 읽기 전용 MCP 서버

작업 폴더에서 `ghp mcp`를 실행하면 표준 입출력으로 읽기 전용 조회를 할 수 있습니다. [클라이언트 설정과 도구](docs/ko/guide.md#읽기-전용-mcp-서버) · [JSON 오류](docs/ko/guide.md#json과-오류)

## 소스에서 빌드

macOS 또는 Linux에서 Git, Go 1.23 이상, `gh auth token --user`를 지원하는 GitHub CLI가 필요합니다.

    git clone https://github.com/justn-hyeok/ghplus.git
    cd ghplus
    mkdir -p ~/.local/bin
    go build -o ~/.local/bin/ghplus ./cmd/ghplus

`~/.local/bin`을 `PATH`에 추가하세요. `ghp`라는 이름이 비어 있다면 `ln -s ghplus ~/.local/bin/ghp`로 단축 명령을 만들 수 있습니다.

## 기여

ghplus는 활발히 개발 중입니다. [테스트 실행](CONTRIBUTING.md#run-locally) · [버그 제보](https://github.com/justn-hyeok/ghplus/issues/new/choose) · [보안 문제 비공개 제보](SECURITY.md)

[업데이트](docs/ko/guide.md#homebrew) · [제거](docs/ko/guide.md#제거) · [MIT 라이선스](LICENSE)
