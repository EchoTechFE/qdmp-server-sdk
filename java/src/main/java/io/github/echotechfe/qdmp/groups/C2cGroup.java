package io.github.echotechfe.qdmp.groups;

import io.github.echotechfe.qdmp.AuthScheme;
import io.github.echotechfe.qdmp.QdmpContext;
import io.github.echotechfe.qdmp.QdmpTransport;
import io.github.echotechfe.qdmp.generated.C2cGamePriceLineData;
import io.github.echotechfe.qdmp.generated.C2cGamePriceLineRequest;
import io.github.echotechfe.qdmp.generated.C2cGamePriceModuleData;
import io.github.echotechfe.qdmp.generated.C2cGamePriceModuleRequest;
import io.github.echotechfe.qdmp.generated.C2cPingData;
import io.github.echotechfe.qdmp.generated.RouteMeta;
import java.util.Map;
import java.util.Objects;
import java.util.regex.Pattern;

/** C2C partner service and game price endpoints requiring an application access token. */
public final class C2cGroup {

  private static final RouteMeta.Entry GAME_PRICE_LINE_ROUTE = RouteMeta.get("c2cGamePriceLine");
  private static final RouteMeta.Entry GAME_PRICE_MODULE_ROUTE =
      RouteMeta.get("c2cGamePriceModule");
  private static final RouteMeta.Entry PING_ROUTE = RouteMeta.get("c2cPing");
  private static final Pattern POSITIVE_INTEGER = Pattern.compile("[1-9][0-9]*");

  private final QdmpTransport transport;

  public C2cGroup(QdmpTransport transport) {
    this.transport = transport;
  }

  /**
   * Queries an eligible game's price history. Confirm the SPU belongs to a supported game before
   * calling this endpoint.
   */
  public C2cGamePriceLineData gamePriceLine(QdmpContext ctx, C2cGamePriceLineRequest request) {
    validateIdAndSpecs(
        request == null ? null : request.getId(), request == null ? null : request.getSpecIDs());
    return transport.post(
        GAME_PRICE_LINE_ROUTE.getPath(),
        AuthScheme.fromWireValue(GAME_PRICE_LINE_ROUTE.getAuthScheme()),
        ctx,
        request,
        C2cGamePriceLineData.class);
  }

  /**
   * Queries the available fixed-price and flash-sale price summaries. Confirm the SPU belongs to a
   * supported game before calling this endpoint.
   */
  public C2cGamePriceModuleData gamePriceModule(
      QdmpContext ctx, C2cGamePriceModuleRequest request) {
    validateIdAndSpecs(
        request == null ? null : request.getId(), request == null ? null : request.getSpecIDs());
    return transport.post(
        GAME_PRICE_MODULE_ROUTE.getPath(),
        AuthScheme.fromWireValue(GAME_PRICE_MODULE_ROUTE.getAuthScheme()),
        ctx,
        request,
        C2cGamePriceModuleData.class);
  }

  /** Checks connectivity to the C2C service. */
  public C2cPingData ping(QdmpContext ctx) {
    return transport.get(
        PING_ROUTE.getPath(),
        AuthScheme.fromWireValue(PING_ROUTE.getAuthScheme()),
        ctx,
        Map.of(),
        C2cPingData.class);
  }

  private static void validateIdAndSpecs(String id, Iterable<String> specIds) {
    validatePositiveInteger("id", id);
    if (specIds != null) {
      for (String specId : specIds) {
        validatePositiveInteger("specIDs item", specId);
      }
    }
  }

  private static void validatePositiveInteger(String name, String value) {
    Objects.requireNonNull(value, name + " must not be null");
    if (!POSITIVE_INTEGER.matcher(value).matches()) {
      throw new IllegalArgumentException(name + " must be a positive decimal integer string");
    }
  }
}
