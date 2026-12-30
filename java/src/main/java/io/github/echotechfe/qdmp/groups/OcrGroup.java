package io.github.echotechfe.qdmp.groups;

import io.github.echotechfe.qdmp.AuthScheme;
import io.github.echotechfe.qdmp.QdmpContext;
import io.github.echotechfe.qdmp.QdmpTransport;
import io.github.echotechfe.qdmp.generated.OcrRecognizeRequest;
import io.github.echotechfe.qdmp.generated.RouteMeta;
import java.util.Map;
import java.util.Objects;

/** Image text recognition endpoint. */
public final class OcrGroup {

  private static final RouteMeta.Entry RECOGNIZE_ROUTE = RouteMeta.get("ocrRecognize");

  private final QdmpTransport transport;

  public OcrGroup(QdmpTransport transport) {
    this.transport = transport;
  }

  /** Returns the OCR result object, whose fields depend on the upstream recognition response. */
  public Map<String, Object> recognize(QdmpContext ctx, OcrRecognizeRequest request) {
    Objects.requireNonNull(request, "request must not be null");
    String imageBase64 =
        Objects.requireNonNull(request.getImageBase64(), "imageBase64 must not be null").trim();
    int commaIndex = imageBase64.indexOf(',');
    if (imageBase64.startsWith("data:")) {
      if (commaIndex < 0) {
        throw new IllegalArgumentException("imageBase64 data URL must contain a comma separator");
      }
      imageBase64 = imageBase64.substring(commaIndex + 1).trim();
    }
    if (imageBase64.isEmpty()) {
      throw new IllegalArgumentException("imageBase64 must not be empty");
    }
    OcrRecognizeRequest normalizedRequest = new OcrRecognizeRequest().imageBase64(imageBase64);
    return transport.post(
        RECOGNIZE_ROUTE.getPath(),
        AuthScheme.fromWireValue(RECOGNIZE_ROUTE.getAuthScheme()),
        ctx,
        normalizedRequest,
        mapClass());
  }

  @SuppressWarnings("unchecked")
  private static Class<Map<String, Object>> mapClass() {
    return (Class<Map<String, Object>>) (Class<?>) Map.class;
  }
}
