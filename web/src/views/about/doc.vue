<template>
  <div class="doc-container">
    <div class="notice-card">
      <div class="notice-title">
        <span>📌</span>
        <span>关于本系统</span>
      </div>
      <p class="notice-text">本系统为个人自用收款网关，仅供本人使用。</p>
    </div>
  </div>
</template>

<style lang="scss" scoped>
.doc-container {
  padding: 20px;
  display: flex;
  flex-direction: column;
  gap: 16px;
}

/* 作者声明 */
.notice-card {
  background: rgba(var(--warning-1), 0.3);
  border: 1px solid rgb(var(--warning-5));
  border-radius: 6px;
  padding: 16px 20px;
}

.notice-title {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 16px;
  font-weight: 600;
  color: rgb(var(--warning-7));
  margin-bottom: 10px;
}

.notice-text {
  margin: 0;
  font-size: 14px;
  line-height: 1.8;
  color: $color-text-1;
  word-break: break-word;
}

.notice-link {
  color: rgb(var(--warning-7));
  text-decoration: underline;

  &:hover {
    color: rgb(var(--warning-9));
  }
}

/* 两列布局 */
.cards-row {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 16px;

  @media (max-width: 768px) {
    grid-template-columns: 1fr;
  }
}

/* 卡片 */
.card {
  background: $color-bg-2;
  border: 1px solid $color-border-2;
  border-radius: 6px;
  padding: 20px;
  box-shadow: $shadow2-center;
}

.card-title {
  font-size: 16px;
  font-weight: 600;
  color: $color-text-1;
}

.divider {
  height: 1px;
  background-color: $color-border-2;
  margin: 12px 0;
}

/* 链接列表 */
.link-list {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: 12px;

  li {
    display: flex;
    flex-direction: column;
    gap: 2px;
  }
}

.label {
  font-size: 12px;
  font-weight: 500;
  color: $color-text-3;
}

.link {
  font-size: 13px;
  color: $color-link;
  text-decoration: none;
  word-break: break-all;

  &:hover {
    color: rgb(var(--link-5));
  }
}

.faq-list {
  li {
    flex-direction: row;
    align-items: center;
    gap: 8px;

    &::before {
      content: "·";
      color: $color-text-3;
      font-size: 18px;
      line-height: 1;
      flex-shrink: 0;
    }
  }
}
</style>
