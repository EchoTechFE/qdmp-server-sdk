package io.github.echotechfe.qdmp.groups;

import static org.assertj.core.api.Assertions.assertThat;
import static org.assertj.core.api.Assertions.assertThatThrownBy;

import io.github.echotechfe.qdmp.QdmpClient;
import io.github.echotechfe.qdmp.QdmpContext;
import io.github.echotechfe.qdmp.errors.QdmpApiError;
import io.github.echotechfe.qdmp.generated.C2cGamePriceLineData;
import io.github.echotechfe.qdmp.generated.C2cGamePriceLineRequest;
import io.github.echotechfe.qdmp.generated.C2cGamePriceModuleData;
import io.github.echotechfe.qdmp.generated.C2cGamePriceModuleRequest;
import io.github.echotechfe.qdmp.generated.C2cPingData;
import io.github.echotechfe.qdmp.generated.IslandJoinedStatus;
import io.github.echotechfe.qdmp.generated.IslandPage;
import io.github.echotechfe.qdmp.generated.OcrRecognizeRequest;
import io.github.echotechfe.qdmp.generated.TagFollowRequest;
import io.github.echotechfe.qdmp.generated.TagFollowingPage;
import io.github.echotechfe.qdmp.testsupport.TestClients;
import java.io.IOException;
import java.util.List;
import okhttp3.mockwebserver.MockResponse;
import okhttp3.mockwebserver.MockWebServer;
import okhttp3.mockwebserver.RecordedRequest;
import org.junit.jupiter.api.AfterEach;
import org.junit.jupiter.api.BeforeEach;
import org.junit.jupiter.api.Test;

class NewOpenApiGroupsTest {

  private MockWebServer server;
  private QdmpClient client;
  private QdmpContext context;
  private QdmpContext appContext;

  @BeforeEach
  void startServer() throws IOException {
    server = new MockWebServer();
    server.start();
    client = TestClients.create(server);
    context = QdmpContext.of("user-access-token");
    appContext = QdmpContext.of("app-access-token");
  }

  @AfterEach
  void stopServer() throws IOException {
    server.shutdown();
  }

  @Test
  void islandSearch_sendsRequiredQueryAndParsesPage() throws Exception {
    server.enqueue(
        ok(
            "{\"items\":[{\"id\":\"island-1\",\"name\":\"哪吒岛\",\"joined\":true,"
                + "\"joinCount\":\"9\"}],\"totalCount\":\"1\"}"));

    IslandPage result =
        client
            .island()
            .search(
                context, IslandSearchParams.builder().keyword("哪吒").limit(20).offset(0).build());

    assertThat(result.getItems()).hasSize(1);
    assertThat(result.getItems().get(0).getName()).isEqualTo("哪吒岛");
    RecordedRequest request = server.takeRequest();
    assertStandardRequest(request, "GET", "/island/v1/search");
    assertThat(request.getRequestUrl().queryParameter("keyword")).isEqualTo("哪吒");
    assertThat(request.getRequestUrl().queryParameter("limit")).isEqualTo("20");
    assertThat(request.getRequestUrl().queryParameter("offset")).isEqualTo("0");
  }

  @Test
  void islandSearch_rejectsKeywordLongerThanOfficialLimit() {
    assertThatThrownBy(() -> IslandSearchParams.builder().keyword("a".repeat(33)).build())
        .isInstanceOf(IllegalArgumentException.class);
    assertThat(server.getRequestCount()).isZero();
  }

  @Test
  void islandSearch_countsUnicodeCodePointsAndRejectsEmptyKeyword() {
    assertThat(IslandSearchParams.builder().keyword("😀".repeat(32)).build()).isNotNull();
    assertThatThrownBy(() -> IslandSearchParams.builder().keyword("").build())
        .isInstanceOf(IllegalArgumentException.class);
  }

  @Test
  void islandIsJoined_sendsIslandIdAndParsesStatus() throws Exception {
    server.enqueue(ok("{\"joined\":true}"));

    IslandJoinedStatus result = client.island().isJoined(context, "island-1");

    assertThat(result.getJoined()).isTrue();
    RecordedRequest request = server.takeRequest();
    assertStandardRequest(request, "GET", "/island/v1/isJoined");
    assertThat(request.getRequestUrl().queryParameter("islandId")).isEqualTo("island-1");
  }

  @Test
  void islandIsJoined_rejectsBlankIdWithoutSendingRequest() {
    assertThatThrownBy(() -> client.island().isJoined(context, " "))
        .isInstanceOf(IllegalArgumentException.class);
    assertThat(server.getRequestCount()).isZero();
  }

  @Test
  void islandJoined_sendsPagingAndOrderBy() throws Exception {
    server.enqueue(ok("{\"items\":[],\"totalCount\":\"0\"}"));

    client
        .island()
        .joined(
            context,
            IslandJoinedParams.builder().limit(10).offset(20).orderBy("LAST_POST_TIME").build());

    RecordedRequest request = server.takeRequest();
    assertStandardRequest(request, "GET", "/island/v1/joined");
    assertThat(request.getRequestUrl().queryParameter("limit")).isEqualTo("10");
    assertThat(request.getRequestUrl().queryParameter("offset")).isEqualTo("20");
    assertThat(request.getRequestUrl().queryParameter("orderBy")).isEqualTo("LAST_POST_TIME");
  }

  @Test
  void tagFollow_postsTagIdAndAcceptsResponseWithoutData() throws Exception {
    server.enqueue(
        new MockResponse().setResponseCode(200).setBody("{\"code\":\"0\",\"message\":\"ok\"}"));

    client.tag().follow(context, new TagFollowRequest().tagId("tag-1"));

    RecordedRequest request = server.takeRequest();
    assertStandardRequest(request, "POST", "/tag/v1/follow");
    assertThat(request.getBody().readUtf8()).isEqualTo("{\"tagId\":\"tag-1\"}");
  }

  @Test
  void tagFollow_rejectsBlankTagIdWithoutSendingRequest() {
    assertThatThrownBy(() -> client.tag().follow(context, new TagFollowRequest().tagId(" ")))
        .isInstanceOf(IllegalArgumentException.class);
    assertThat(server.getRequestCount()).isZero();
  }

  @Test
  void tagFollowing_sendsPagingAndParsesItems() throws Exception {
    server.enqueue(ok("{\"items\":[{\"id\":\"tag-1\",\"name\":\"敖丙\"}],\"totalCount\":\"1\"}"));

    TagFollowingPage result = client.tag().following(context, "20", "5");

    assertThat(result.getItems()).hasSize(1);
    RecordedRequest request = server.takeRequest();
    assertStandardRequest(request, "GET", "/tag/v1/following");
    assertThat(request.getRequestUrl().queryParameter("limit")).isEqualTo("20");
    assertThat(request.getRequestUrl().queryParameter("offset")).isEqualTo("5");
  }

  @Test
  void tagFollowing_appliesOfficialOffsetAndLimitBound() {
    assertThatThrownBy(() -> client.tag().following(context, null, "981"))
        .isInstanceOf(IllegalArgumentException.class);
    assertThat(server.getRequestCount()).isZero();
  }

  @Test
  void c2cGamePriceLine_postsApplicationTokenRequestAndParsesData() throws Exception {
    server.enqueue(
        ok(
            "{\"prices\":[],\"availableBucketLengths\":[\"1d\"],"
                + "\"spuInfo\":{\"id\":\"9007199254740993\",\"name\":\"游戏商品\","
                + "\"cover\":\"cover\",\"publishPrice\":\"10\"}}"));

    C2cGamePriceLineRequest requestBody =
        new C2cGamePriceLineRequest()
            .id("9007199254740993")
            .bucketLength("1d")
            .specIDs(List.of("2"));
    C2cGamePriceLineData result = client.c2c().gamePriceLine(appContext, requestBody);

    assertThat(result.getSpuInfo().getId()).isEqualTo("9007199254740993");
    RecordedRequest request = server.takeRequest();
    assertStandardRequest(request, "POST", "/c2c-openapi/v1/gamePriceLine", "app-access-token");
    String body = request.getBody().readUtf8();
    assertThat(body).contains("\"id\":\"9007199254740993\"");
    assertThat(body).contains("\"specIDs\":[\"2\"]");
  }

  @Test
  void c2cGamePriceModule_postsRequestAndParsesSummaries() throws Exception {
    server.enqueue(
        ok(
            "{\"priceSummaryList\":[{\"priceTitle\":\"固定价\",\"price\":10,"
                + "\"priceIncreaseRatio\":0,\"volumeTitle\":\"成交量\",\"volume\":1,"
                + "\"sellingCountTitle\":\"在售\",\"sellingCount\":2,"
                + "\"tradeType\":\"FIXED\",\"currency\":\"CNY\"}]}"));

    C2cGamePriceModuleData result =
        client
            .c2c()
            .gamePriceModule(
                appContext, new C2cGamePriceModuleRequest().id("123").specIDs(List.of("3")));

    assertThat(result.getPriceSummaryList()).hasSize(1);
    RecordedRequest request = server.takeRequest();
    assertStandardRequest(request, "POST", "/c2c-openapi/v1/gamePriceModule", "app-access-token");
    assertThat(request.getBody().readUtf8()).contains("\"specIDs\":[\"3\"]");
  }

  @Test
  void c2cPriceMethods_rejectNonPositiveDecimalIdsWithoutSendingRequest() {
    assertThatThrownBy(
            () ->
                client
                    .c2c()
                    .gamePriceLine(
                        appContext, new C2cGamePriceLineRequest().id("01").specIDs(List.of("2"))))
        .isInstanceOf(IllegalArgumentException.class);
    assertThatThrownBy(
            () ->
                client
                    .c2c()
                    .gamePriceModule(
                        appContext, new C2cGamePriceModuleRequest().id("1").specIDs(List.of("0"))))
        .isInstanceOf(IllegalArgumentException.class);
    assertThat(server.getRequestCount()).isZero();
  }

  @Test
  void c2cPing_usesStandardAccessToken() throws Exception {
    server.enqueue(ok("{\"message\":\"pong\"}"));

    C2cPingData result = client.c2c().ping(appContext);

    assertThat(result.getMessage()).isEqualTo("pong");
    assertStandardRequest(server.takeRequest(), "GET", "/c2c-openapi/v1/ping", "app-access-token");
  }

  @Test
  void ocrRecognize_postsImageBase64AndReturnsOpenResponseObject() throws Exception {
    server.enqueue(ok("{\"text\":\"hello\",\"blocks\":[{\"text\":\"hello\"}]}"));

    var result = client.ocr().recognize(context, new OcrRecognizeRequest().imageBase64("aGVsbG8="));

    assertThat(result).containsEntry("text", "hello");
    RecordedRequest request = server.takeRequest();
    assertStandardRequest(request, "POST", "/ocr/v1/recognize");
    assertThat(request.getBody().readUtf8()).isEqualTo("{\"imageBase64\":\"aGVsbG8=\"}");
  }

  @Test
  void gamePriceRejectsHttpAndBusinessFailuresBeforeDecodingData() {
    server.enqueue(
        new MockResponse().setResponseCode(403).setBody("{\"code\":0,\"message\":\"denied\"}"));
    server.enqueue(
        new MockResponse().setBody("{\"code\":\"10009\",\"message\":\"denied\",\"data\":{}}"));
    C2cGamePriceLineRequest request = new C2cGamePriceLineRequest().id("123");
    assertThatThrownBy(() -> client.c2c().gamePriceLine(appContext, request))
        .isInstanceOfSatisfying(
            QdmpApiError.class,
            error -> {
              assertThat(error.getHttpStatus()).isEqualTo(403);
              assertThat(error.getCode()).isEqualTo("0");
            });
    assertThatThrownBy(() -> client.c2c().gamePriceLine(appContext, request))
        .isInstanceOfSatisfying(
            QdmpApiError.class,
            error -> {
              assertThat(error.getHttpStatus()).isEqualTo(200);
              assertThat(error.getCode()).isEqualTo("10009");
            });
  }

  @Test
  void ocrRecognize_stripsDataUrlPrefixWithoutChangingRequest() throws Exception {
    server.enqueue(ok("{\"text\":\"hello\"}"));
    OcrRecognizeRequest request =
        new OcrRecognizeRequest().imageBase64(" data:image/png;base64, aGVsbG8= ");

    client.ocr().recognize(context, request);

    assertThat(request.getImageBase64()).isEqualTo(" data:image/png;base64, aGVsbG8= ");
    RecordedRequest recorded = server.takeRequest();
    assertStandardRequest(recorded, "POST", "/ocr/v1/recognize");
    assertThat(recorded.getBody().readUtf8()).isEqualTo("{\"imageBase64\":\"aGVsbG8=\"}");
  }

  @Test
  void ocrRecognize_rejectsEmptyImageWithoutSendingRequest() {
    assertThatThrownBy(
            () ->
                client
                    .ocr()
                    .recognize(
                        context, new OcrRecognizeRequest().imageBase64("data:image/png;base64,")))
        .isInstanceOf(IllegalArgumentException.class);
    assertThat(server.getRequestCount()).isZero();
  }

  private static MockResponse ok(String data) {
    return new MockResponse()
        .setResponseCode(200)
        .setBody("{\"code\":\"0\",\"message\":\"ok\",\"data\":" + data + "}");
  }

  private static void assertStandardRequest(RecordedRequest request, String method, String path) {
    assertStandardRequest(request, method, path, "user-access-token");
  }

  private static void assertStandardRequest(
      RecordedRequest request, String method, String path, String accessToken) {
    assertThat(request.getMethod()).isEqualTo(method);
    assertThat(request.getRequestUrl().encodedPath()).isEqualTo(path);
    assertThat(request.getHeader("access-token")).isEqualTo(accessToken);
    assertThat(request.getHeader("x-echo-qdmp-version")).isEqualTo("1.0");
  }
}
