package io.github.echotechfe.qdmp.groups;

import java.util.LinkedHashMap;
import java.util.Map;
import java.util.Objects;

/** Query parameters for {@code GET /island/v1/search}. */
public final class IslandSearchParams {

  private final String keyword;
  private final Integer limit;
  private final Integer offset;

  private IslandSearchParams(Builder builder) {
    this.keyword = Objects.requireNonNull(builder.keyword, "keyword must not be null");
    if (keyword.isEmpty()) {
      throw new IllegalArgumentException("keyword must not be empty");
    }
    if (keyword.codePointCount(0, keyword.length()) > 32) {
      throw new IllegalArgumentException("keyword must be at most 32 characters");
    }
    this.limit = validateLimit(builder.limit);
    this.offset = validateOffset(builder.offset);
  }

  public static Builder builder() {
    return new Builder();
  }

  Map<String, Object> toQueryMap() {
    Map<String, Object> query = new LinkedHashMap<>();
    query.put("keyword", keyword);
    query.put("limit", limit);
    query.put("offset", offset);
    return query;
  }

  static Integer validateLimit(Integer limit) {
    if (limit != null && (limit < 1 || limit > 50)) {
      throw new IllegalArgumentException("limit must be between 1 and 50");
    }
    return limit;
  }

  static Integer validateOffset(Integer offset) {
    if (offset != null && offset < 0) {
      throw new IllegalArgumentException("offset must be non-negative");
    }
    return offset;
  }

  /** Builder for {@link IslandSearchParams}. */
  public static final class Builder {

    private String keyword;
    private Integer limit;
    private Integer offset;

    private Builder() {}

    public Builder keyword(String keyword) {
      this.keyword = keyword;
      return this;
    }

    public Builder limit(int limit) {
      this.limit = limit;
      return this;
    }

    public Builder offset(int offset) {
      this.offset = offset;
      return this;
    }

    public IslandSearchParams build() {
      return new IslandSearchParams(this);
    }
  }
}
