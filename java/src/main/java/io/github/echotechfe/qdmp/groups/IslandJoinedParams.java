package io.github.echotechfe.qdmp.groups;

import java.util.LinkedHashMap;
import java.util.Map;

/** Query parameters for {@code GET /island/v1/joined}. */
public final class IslandJoinedParams {

  private final Integer limit;
  private final Integer offset;
  private final String orderBy;

  private IslandJoinedParams(Builder builder) {
    this.limit = IslandSearchParams.validateLimit(builder.limit);
    this.offset = IslandSearchParams.validateOffset(builder.offset);
    this.orderBy = builder.orderBy;
    if (orderBy != null && !orderBy.equals("JOIN_TIME") && !orderBy.equals("LAST_POST_TIME")) {
      throw new IllegalArgumentException("orderBy must be JOIN_TIME or LAST_POST_TIME");
    }
  }

  public static Builder builder() {
    return new Builder();
  }

  Map<String, Object> toQueryMap() {
    Map<String, Object> query = new LinkedHashMap<>();
    query.put("limit", limit);
    query.put("offset", offset);
    query.put("orderBy", orderBy);
    return query;
  }

  /** Builder for {@link IslandJoinedParams}. */
  public static final class Builder {

    private Integer limit;
    private Integer offset;
    private String orderBy;

    private Builder() {}

    public Builder limit(int limit) {
      this.limit = limit;
      return this;
    }

    public Builder offset(int offset) {
      this.offset = offset;
      return this;
    }

    public Builder orderBy(String orderBy) {
      this.orderBy = orderBy;
      return this;
    }

    public IslandJoinedParams build() {
      return new IslandJoinedParams(this);
    }
  }
}
