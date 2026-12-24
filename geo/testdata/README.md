# 追跡するテストデータの決まり

行政区域（N03）と標高（G04-c）は、合成データだけを追跡する。この2つについては、配布物の本体、切り出し、そこから計算した座標・標高・距離などの値は、このリポジトリの文書とコードに載せない。実物は手元に置いた ZIP を `GEO_TEST_ZIP_DIR` で指定して読み、テストは件数、桁数、ハッシュ、値の範囲、不変条件だけを確かめる。人口は、下に書いた出典と利用規約のもとで切り出しを追跡する。

合成の N03・G04-c 形式のファイルには、先頭の1,000バイト以内に `synthetic` の文字列を入れる。`TestSurveyFixturesAreSynthetic` は、この印が無いファイルがリポジトリのどこかにあると失敗する。ZIP の中身と、印を付けた実物は見分けられないので、足すときは差分も確かめる。

# N03 のテストデータ

`n03-synthetic.geojson` は合成データで、実在の行政区域ではない。配布物の形式（`crs`、`N03_001`〜`N03_005` と `N03_007`、MultiPolygon、JSON の構造）に合わせ、次のように作った。

- 名前は実在しない「架空県」「架空東市」「架空郡」「架空西町」。
- コードは `99901`・`99902`。都道府県コードは `01`〜`47` なので、実在のコードと重ならない。
- 座標は、中心の周りに等しい角度で点を置き、半径を正弦で揺らす式から作った閉じた輪。小数9桁を基本とし、一部を15桁にした。

`rectangles.geojson` はテスト用に作った矩形で、実際の行政区域ではない。架空のコードに、穴のある Polygon、飛び地を持つ MultiPolygon、同じコードの別地物、共有辺、null と空文字列の所属未定地を組み合わせた。境界や内外の期待値は記載した座標から求める。精度の限界や壊れた構造はテスト内で作る。

ZIP は fixture として保存せず、通常テストが `archive/zip.Writer` でメモリ上に作る。

## N03 の実物テスト

対象は国土交通省「国土数値情報（行政区域データ）」の群馬県、2026年1月1日基準の GeoJSON。配布ページは https://nlftp.mlit.go.jp/ksj/gml/datalist/KsjTmplt-N03-2026.html 、取得元は https://nlftp.mlit.go.jp/ksj/gml/data/N03/N03-2026/N03-20260101_10_GML.zip 。取得日時は2026年11月22日19:41 JST。ZIP は3,615,329バイト、SHA-256 は `0981c3412b098ff2a9947e7a8bc57bc353275c2c337b76f7adea52c08b0d7b07`。

元 ZIP をリポジトリ外に保存し、そのディレクトリを `GEO_TEST_ZIP_DIR` に指定したときだけ動く。テストからダウンロードしない。

```sh
GEO_TEST_ZIP_DIR=/path/to/zip-directory go test ./geo -run 'TestRead(N03|Population|Elevation)FullZIP' -v -count=1
```

実物テストは SHA-256、地物・ポリゴン・輪・頂点の件数、小数部の最大の桁数を照合する。前橋市役所付近の点が `10201` に入ることと、ReadN03 の所要時間、同じ1点の Locate の所要時間も確認する。1回の Locate が時計の分解能を下回る場合に備え、10,000回の平均時間も出す。

# 人口のテストデータ

出典: 総務省統計局「令和2年国勢調査に関する地域メッシュ統計」（政府統計の総合窓口 e-Stat）。500mメッシュ、統計表 `T001141`、1次メッシュ `5439`、JGD2011 を使用した。[配布ページ](https://www.e-stat.go.jp/gis/statmap-search?type=1&toukeiCode=00200521&toukeiYear=2020&aggregateUnit=H&serveyId=H002005112020&statsId=T001141&datum=2011&meshCode=5439&download_disp_flg=1)、[取得元 ZIP](https://www.e-stat.go.jp/gis/statmap-search/data?statsId=T001141&code=5439&downloadType=2)。

`tblT001141H5439.txt` は、上の統計データを municipality-stats のテスト用に切り出して作成した。[e-Stat 利用規約](https://www.e-stat.go.jp/terms-of-use)と[統計地理情報システム機能利用規約](https://www.e-stat.go.jp/gis-terms)に従い、出典と加工内容を示す。

取得日時は2026年11月22日19:54:57 JST。元 ZIP は897,729バイトで、SHA-256 は `73b15df636c53d6e27d80c6def25c582814800c9403df811183e43a5da54196f`。ZIP 内の本文は2,761,605バイト、SHA-256 は `32d3bb761e2dd13c0be08a850ee9f7820c3f4eb7b4f2ca11f81a17de0b93cd5a`。

設計3.1に記録された ZIP の SHA-256 `3163b3b217d22422cff3b631b5a0fe91119a2f54113ae60463fdc63109debe87` とは異なる。19:56:41 JST の再取得でも ZIP の SHA-256 は `b68e6a0c54f54cbc955c6ecff74e87a964775abe60249fac2ef9548b5fa93054` に変わったが、本文の SHA-256 は一致した。この2回では ZIP 内のファイル時刻が変わり、ZIP 全体で7バイトの差があった。設計の記録は変更していない。実物テストは設計の ZIP と19:54取得分の ZIP のハッシュを受け付け、本文のハッシュも検査する。未記録の ZIP は失敗とし、内容と出典を確認してから期待値を更新する。

ZIP 内の `tblT001141H5439.txt` を改行込みのバイト列に分け、表題の1〜2行目と、HTKSYORI が `0`・`1`・`2` で最初に現れるデータ行を元の順で連結した。切り出した物理行番号は3・12・13、メッシュコードは `543900013`・`543900041`・`543900042`、総人口はそれぞれ13・22・10人。表題2行、全54列、Shift_JIS、全角空白、秘匿等の印、CRLF、末尾の改行を含め、残した行のバイトは変更していない。fixture の SHA-256 は `458f1b3e4099da532d9bf8d5e5f7a2a57e02ef40f5a1bdca602a1533599fc7fa`。`.gitattributes` で人口 txt の改行変換を無効にしている。

人口0、記号、壊れた表題・列数・文字コードや ZIP はテスト内で作る。人口の正の行でも、HTKSYORI・HTKSAKI・GASSAN や他の49項目によって人口総数を移し替えないことを確かめる。実物テストは表題を除く18,334行、HTKSYORI の `0` が15,392行・`1` が1,342行・`2` が1,600行、全行の総人口が正であることを設計3.1と照合する。今回計測した人口の合計5,018,881人と返り値の合計も照合し、`ReadPopulation` の所要時間を出す。

# G04-c のテストデータ

`elevation-synthetic.xml` は合成データで、標高・傾斜の値はすべて架空。配布物の XML の構造（BOM、CRLF と LF の混在、名前空間の宣言、recordType の10項目、Grid、rangeParameters、`ksj:tertiaryMeshCode`、coverageFunction）に合わせ、2地物・3行にした。メッシュコードは人口のテストデータと同じ `543900013`・`543900041`・`543900042` を使う。メッシュコードは緯度経度の格子の番号で、標高の値を含まない。`.gitattributes` で XML の改行変換を無効にしている。

ZIP 内のファイル名の検査には配布物の形式の名前が要るので、テストは読み込んだ内容を `G04-c-11_5439-jgd.xml` という名前でメモリ上の ZIP に入れる。

負の標高・0・`unknown` と壊れた構造はテスト内で作る。通常テストは通信せず、必要な XML と無関係なファイルをメモリ上の ZIP に入れて読む。名前空間は接頭辞ではなく URI で検査し、表題の順・平均標高の単位・各 DataBlock の参照先・親番号・重複と、失敗時の原因および位置を確かめる。

## G04-c の実物テスト

対象は国土数値情報（標高・傾斜度4次メッシュデータ）（国土交通省）の2011年度版、1次メッシュ `5439`、JGD2000。[配布ページ](https://nlftp.mlit.go.jp/ksj/gml/datalist/KsjTmplt-G04-c.html)、[取得元 ZIP](https://nlftp.mlit.go.jp/ksj/gml/data/G04-c/G04-c-11/G04-c-11_5439-jgd_GML.zip)。利用条件は配布元に従う。

取得日時は2026年11月22日20:38:50 JST。ZIP は1,248,526バイト、SHA-256 は `6f08d55ff4b000592fa15058f28ae184c2273ef10ed06828a3e50acc32242e0f`。ZIP 内の XML の本文の `content_sha256` は `e7dbfd8607d12e72a0ef49b188cda0dd365174d69d8b0ae0fdcc573c741b98df`。実物テストはこの本文の SHA-256 を照合し、ZIP 全体の SHA-256 はログに残す。ZIP 全体のハッシュの違いだけでは失敗にしない。

実物テストは行数、`unknown` の件数、メッシュコードの順、平均標高がありえる範囲に入ることを確かめる。

# 代表点と平均標高の実物確認

`TestRepresentativesFullZIP` と `BenchmarkRepresentativesFullZIP` は、上記の N03、人口、G04-c の実物を使う。`GEO_TEST_ZIP_DIR` が未設定なら Skip し、設定済みで必要な ZIP が無ければ失敗する。人口と G04-c は本文の SHA-256、N03 は ZIP の SHA-256 を上記の記録と照合する。

```sh
GEO_TEST_ZIP_DIR=/path/to/zip-directory go test ./geo -run '^TestRepresentativesFullZIP$' -v -count=1
GEO_TEST_ZIP_DIR=/path/to/zip-directory go test ./geo -run '^$' -bench '^BenchmarkRepresentativesFullZIP$' -benchtime=5x -count=3
```

対象の区域の外接矩形の全体が 5439 に入ることをテストで確かめる。このため、区域が5439の外へ続く町を一部の人口だけで計算する問題は含まない。加重平均の座標の分母は `Locate` の固定精度に収まるとは限らないため、実物テスト内では有理数の外積と輪の内外判定で、丸めずに区域との照合を行う。`Locate` の入力条件と処理は変えていない。標高は粗い確認として0〜300 mに入ることだけを要求する。計算結果は固定の期待値にも文書にも残さない。
