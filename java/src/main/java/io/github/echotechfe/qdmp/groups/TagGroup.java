package io.github.echotechfe.qdmp.groups;

import io.github.echotechfe.qdmp.AuthScheme;
import io.github.echotechfe.qdmp.QdmpContext;
import io.github.echotechfe.qdmp.QdmpTransport;
import io.github.echotechfe.qdmp.generated.RouteMeta;
import io.github.echotechfe.qdmp.generated.TagDetail200ResponseAllOfData;
import io.github.echotechfe.qdmp.generated.TagFollowRequest;
import io.github.echotechfe.qdmp.generated.TagFollowingPage;
import io.github.echotechfe.qdmp.generated.TagSearch200ResponseAllOfData;
import java.util.LinkedHashMap;
import java.util.Map;

/** Tag detail, search, follow, and following endpoints. */
public final class TagGroup {

  private static final RouteMeta.Entry DETAIL_ROUTE = RouteMeta.get("tagDetail");
  private static final RouteMeta.Entry SEARCH_ROUTE = RouteMeta.get("tagSearch");
  private static final RouteMeta.Entry FOLLOW_ROUTE = RouteMeta.get("tagFollow");
  private static final RouteMeta.Entry FOLLOWING_ROUTE = RouteMeta.get("tagFollowing");

  private final QdmpTransport transport;

  public TagGroup(QdmpTransport transport) {
    this.transport = transport;
  }

  /**
   * Fetches a single tag's details.
   *
   * @param ctx the calling context, carrying the required access token
   * @param id the tag ID
   * @return the tag details
   */
  public TagDetail200ResponseAllOfData detail(QdmpContext ctx, String id) {
    return transport.get(
        DETAIL_ROUTE.getPath(),
        AuthScheme.fromWireValue(DETAIL_ROUTE.getAuthScheme()),
        ctx,
        Map.of("id", id),
        TagDetail200ResponseAllOfData.class);
  }

  /**
   * Searches tags by keyword/category filters.
   *
   * @param ctx the calling context, carrying the required access token
   * @param params the search filters
   * @return the matching tags and total count
   */
  public TagSearch200ResponseAllOfData search(QdmpContext ctx, TagSearchParams params) {
    return transport.get(
        SEARCH_ROUTE.getPath(),
        AuthScheme.fromWireValue(SEARCH_ROUTE.getAuthScheme()),
        ctx,
        params.toQueryMap(),
        TagSearch200ResponseAllOfData.class);
  }

  /** Follows a tag for the current user. The successful response has no data field. */
  public void follow(QdmpContext ctx, TagFollowRequest request) {
    if (request == null || request.getTagId() == null || request.getTagId().isBlank()) {
      throw new IllegalArgumentException("tagId must not be blank");
    }
    transport.post(
        FOLLOW_ROUTE.getPath(),
        AuthScheme.fromWireValue(FOLLOW_ROUTE.getAuthScheme()),
        ctx,
        request,
        Object.class);
  }

  /** Lists tags followed by the current user. */
  public TagFollowingPage following(QdmpContext ctx, String limit, String offset) {
    validateFollowingPage(limit, offset);
    Map<String, Object> query = new LinkedHashMap<>();
    query.put("limit", limit);
    query.put("offset", offset);
    return transport.get(
        FOLLOWING_ROUTE.getPath(),
        AuthScheme.fromWireValue(FOLLOWING_ROUTE.getAuthScheme()),
        ctx,
        query,
        TagFollowingPage.class);
  }

  private static void validateFollowingPage(String limit, String offset) {
    int pageLimit = limit == null ? 20 : parseNonNegativeInteger("limit", limit);
    int pageOffset = offset == null ? 0 : parseNonNegativeInteger("offset", offset);
    if (pageLimit < 1 || (long) pageOffset + pageLimit > 1000) {
      throw new IllegalArgumentException("offset + limit must be between 1 and 1000");
    }
  }

  private static int parseNonNegativeInteger(String name, String value) {
    try {
      int parsed = Integer.parseInt(value);
      if (parsed < 0) {
        throw new IllegalArgumentException(name + " must be non-negative");
      }
      return parsed;
    } catch (NumberFormatException e) {
      throw new IllegalArgumentException(name + " must be a non-negative integer", e);
    }
  }
}
