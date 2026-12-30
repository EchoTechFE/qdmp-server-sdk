package io.github.echotechfe.qdmp.groups;

import io.github.echotechfe.qdmp.AuthScheme;
import io.github.echotechfe.qdmp.QdmpContext;
import io.github.echotechfe.qdmp.QdmpTransport;
import io.github.echotechfe.qdmp.generated.IslandDetail200ResponseAllOfData;
import io.github.echotechfe.qdmp.generated.IslandJoinedStatus;
import io.github.echotechfe.qdmp.generated.IslandPage;
import io.github.echotechfe.qdmp.generated.RouteMeta;
import java.util.Map;

/**
 * {@code island} group: island detail, search, membership, and joined-island endpoints using the
 * standard access-token headers.
 */
public final class IslandGroup {

  private static final RouteMeta.Entry DETAIL_ROUTE = RouteMeta.get("islandDetail");
  private static final RouteMeta.Entry SEARCH_ROUTE = RouteMeta.get("islandSearch");
  private static final RouteMeta.Entry IS_JOINED_ROUTE = RouteMeta.get("islandIsJoined");
  private static final RouteMeta.Entry JOINED_ROUTE = RouteMeta.get("islandJoined");

  private final QdmpTransport transport;

  public IslandGroup(QdmpTransport transport) {
    this.transport = transport;
  }

  /**
   * Fetches an island's details. Confirmed callable with an app-level ({@code CLIENT_CREDENTIALS})
   * token in real testing, unlike most other "standard" endpoints -- see {@code
   * shared/openapi.yaml}.
   *
   * @param ctx the calling context, carrying the required access token
   * @param id the island ID
   * @return the island details
   */
  public IslandDetail200ResponseAllOfData detail(QdmpContext ctx, String id) {
    return transport.get(
        DETAIL_ROUTE.getPath(),
        AuthScheme.fromWireValue(DETAIL_ROUTE.getAuthScheme()),
        ctx,
        Map.of("id", id),
        IslandDetail200ResponseAllOfData.class);
  }

  /** Searches islands by keyword. The endpoint accepts an access token. */
  public IslandPage search(QdmpContext ctx, IslandSearchParams params) {
    return transport.get(
        SEARCH_ROUTE.getPath(),
        AuthScheme.fromWireValue(SEARCH_ROUTE.getAuthScheme()),
        ctx,
        params.toQueryMap(),
        IslandPage.class);
  }

  /** Checks whether the current user has joined an island using a user access token. */
  public IslandJoinedStatus isJoined(QdmpContext ctx, String islandId) {
    if (islandId == null || islandId.isBlank()) {
      throw new IllegalArgumentException("islandId must not be blank");
    }
    return transport.get(
        IS_JOINED_ROUTE.getPath(),
        AuthScheme.fromWireValue(IS_JOINED_ROUTE.getAuthScheme()),
        ctx,
        Map.of("islandId", islandId),
        IslandJoinedStatus.class);
  }

  /** Lists islands joined by the current user using a user access token. */
  public IslandPage joined(QdmpContext ctx, IslandJoinedParams params) {
    return transport.get(
        JOINED_ROUTE.getPath(),
        AuthScheme.fromWireValue(JOINED_ROUTE.getAuthScheme()),
        ctx,
        params.toQueryMap(),
        IslandPage.class);
  }
}
