<template>
  <div class="detail-page">
    <EditAniView ref="editAniRef" @saved="load"/>
    <CoverView ref="coverRef"/>
    <PlayStartView ref="playStartRef"/>
    <div v-if="backdropUrl"
         class="detail-backdrop"
         :class="{'is-blurred': !detail.backdrop}"
         :style="{backgroundImage: `url(${backdropUrl})`}"
         aria-hidden="true"/>
    <div class="detail-scrim" aria-hidden="true"/>
    <el-scrollbar ref="scrollbarRef" class="detail-scroll">
      <div class="detail-content app-page-padding">
        <header class="detail-topbar">
          <button class="detail-round-btn" type="button" aria-label="返回" title="返回" @click="goBack">
            <el-icon><ArrowLeft/></el-icon>
          </button>
          <img v-if="detail.logo" class="detail-logo" :src="proxyImage(detail.logo)" alt="">
        </header>

        <el-skeleton v-if="loading && !ani" animated>
          <template #template>
            <div class="detail-hero">
              <el-skeleton-item variant="image" class="detail-poster"/>
              <div class="detail-info">
                <el-skeleton-item variant="h1" class="sk-title"/>
                <el-skeleton-item variant="text" class="sk-meta"/>
                <el-skeleton-item variant="button" class="sk-play"/>
                <el-skeleton-item v-for="idx in 3" :key="idx" variant="text" class="sk-line"/>
              </div>
            </div>
          </template>
        </el-skeleton>

        <el-empty v-else-if="!ani" :description="loadError || '订阅不存在或已删除'">
          <el-button v-if="loadError" bg text icon="Refresh" @click="load">重试</el-button>
          <el-button bg text icon="Back" @click="goBack">返回</el-button>
        </el-empty>

        <template v-else>
          <section class="detail-hero">
            <div class="detail-poster">
              <img v-if="ani.cover" :src="toApiFile(ani.cover)" :alt="ani.title">
              <el-icon v-else class="detail-poster-empty"><Picture/></el-icon>
            </div>
            <div class="detail-info">
              <div class="detail-title-row">
                <h1 class="detail-title">{{ ani.title }}</h1>
                <button class="detail-icon-btn" type="button" title="编辑订阅" aria-label="编辑订阅"
                        @click="editAniRef?.show(ani)">
                  <el-icon><EditPen/></el-icon>
                </button>
                <button class="detail-icon-btn" type="button" title="编辑封面" aria-label="编辑封面"
                        @click="coverRef?.show(ani)">
                  <el-icon><Picture/></el-icon>
                </button>
              </div>
              <div class="detail-meta">
                <span v-if="scoreText" class="detail-score">
                  <span class="detail-score-star">★</span>{{ scoreText }}
                </span>
                <span v-for="(text, idx) in metaItems" :key="idx">{{ text }}</span>
              </div>
              <div class="detail-actions">
                <button class="detail-play-btn"
                        type="button"
                        :disabled="!firstPlayable"
                        :title="firstPlayable ? '播放第一集已下载剧集' : '暂无已下载剧集'"
                        @click="play(firstPlayable)">
                  <el-icon><CaretRight/></el-icon>
                  <span>播放</span>
                </button>
                <el-dropdown trigger="click" placement="bottom-start">
                  <button class="detail-round-btn" type="button" aria-label="更多操作" title="更多">
                    <el-icon><MoreFilled/></el-icon>
                  </button>
                  <template #dropdown>
                    <el-dropdown-menu>
                      <el-dropdown-item :icon="RefreshRight" @click="refreshAni">刷新</el-dropdown-item>
                      <el-dropdown-item :icon="RefreshRight" @click="scrape(false)">刮削</el-dropdown-item>
                      <el-dropdown-item :icon="Refresh" @click="scrape(true)">刮削 [F]</el-dropdown-item>
                    </el-dropdown-menu>
                  </template>
                </el-dropdown>
              </div>
              <template v-if="overview">
                <p ref="overviewRef" class="detail-overview" :class="{'is-expanded': overviewExpanded}">
                  {{ overview }}
                </p>
                <button v-if="overviewOverflow"
                        class="detail-more"
                        type="button"
                        @click="overviewExpanded = !overviewExpanded">
                  {{ overviewExpanded ? '收起' : '更多' }}
                </button>
              </template>
            </div>
          </section>

          <section class="detail-season">
            <h2 class="detail-season-title">{{ seasonTitle }}</h2>
            <div v-if="episodes.length"
                 class="episode-scroller"
                 :class="{'can-prev': canScrollPrev, 'can-next': canScrollNext}">
              <div ref="episodeRowRef" class="episode-row" @scroll="updateEpisodeNav">
                <article v-for="ep in episodes"
                         :key="ep.playItem?.filename || ep.episode"
                         class="episode-card"
                         :class="{'is-playable': ep.playItem}"
                         v-bind="ep.playItem ? {role: 'button', tabindex: 0} : {}"
                         @click="play(ep)"
                         @keydown.enter="play(ep)">
                  <div class="episode-thumb">
                    <img v-if="ep.still" :src="proxyImage(ep.still)" :alt="episodeTitle(ep)" loading="lazy">
                    <span v-else class="episode-thumb-empty">E{{ String(ep.episode).padStart(2, '0') }}</span>
                    <span v-if="ep.playItem" class="episode-play-icon" aria-hidden="true">
                      <el-icon><CaretRight/></el-icon>
                    </span>
                    <span v-else class="episode-badge">未下载</span>
                  </div>
                  <div class="episode-title" :title="episodeTitle(ep)">{{ episodeTitle(ep) }}</div>
                  <div class="episode-meta">
                    <span v-for="(text, idx) in episodeMeta(ep)" :key="idx">{{ text }}</span>
                  </div>
                  <p v-if="ep.overview" class="episode-overview">{{ ep.overview }}</p>
                </article>
              </div>
              <button v-if="canScrollPrev" class="episode-nav is-prev" type="button" aria-label="上一页"
                      @click="scrollEpisodes(-1)">
                <el-icon><ArrowLeft/></el-icon>
              </button>
              <button v-if="canScrollNext" class="episode-nav is-next" type="button" aria-label="下一页"
                      @click="scrollEpisodes(1)">
                <el-icon><ArrowRight/></el-icon>
              </button>
            </div>
            <div v-else class="detail-empty">暂无剧集信息</div>
          </section>
        </template>
      </div>
    </el-scrollbar>
  </div>
</template>

<script setup>
import {computed, ref, watch} from "vue";
import {useRoute, useRouter} from "vue-router";
import {useResizeObserver} from "@vueuse/core";
import {
  ArrowLeft,
  ArrowRight,
  CaretRight,
  EditPen,
  MoreFilled,
  Picture,
  Refresh,
  RefreshRight
} from "@element-plus/icons-vue";
import {ElMessage} from "element-plus";
import dayjs from "dayjs";
import EditAniView from "./EditAniView.vue";
import CoverView from "./CoverView.vue";
import PlayStartView from "@/view/play/PlayStartView.vue";
import {proxyImage, showScore, toApiFile} from "@/js/global.js";
import * as http from "@/js/http.js";

const route = useRoute()
const router = useRouter()

const editAniRef = ref()
const coverRef = ref()
const playStartRef = ref()
const scrollbarRef = ref()
const overviewRef = ref()
const episodeRowRef = ref()

const loading = ref(false)
const loadError = ref('')
const detail = ref({})
const overviewExpanded = ref(false)
const overviewOverflow = ref(false)
const canScrollPrev = ref(false)
const canScrollNext = ref(false)

const ani = computed(() => detail.value.ani)
const episodes = computed(() => detail.value.episodes || [])
const firstPlayable = computed(() => episodes.value.find(ep => ep.playItem))
// 逐行去除首尾空白（含全角空格），避免段首缩进不一致
const overview = computed(() => detail.value.overview?.split('\n').map(line => line.trim()).join('\n').trim() || '')
const seasonTitle = computed(() => ani.value.ova ? '视频' : `第 ${ani.value.season || 1} 季`)

// 无 TMDB 背景图时以封面模糊铺底
const backdropUrl = computed(() => {
  if (detail.value.backdrop) {
    return proxyImage(detail.value.backdrop)
  }
  return ani.value?.cover ? toApiFile(ani.value.cover) : ''
})

const scoreText = computed(() => {
  const score = Number(ani.value?.score)
  return showScore.value && score > 0 ? score.toFixed(1) : ''
})

const metaItems = computed(() => {
  const {genres = [], seasonCount} = detail.value
  return [
    ani.value?.year ? String(ani.value.year) : '',
    seasonCount > 0 ? `共 ${seasonCount} 季` : '',
    genres.join(' / ')
  ].filter(Boolean)
})

const episodeTitle = ep => {
  if (ep.name) {
    return `${ep.episode}. ${ep.name}`
  }
  if (ani.value.ova && ep.playItem) {
    return ep.playItem.name
  }
  return `第 ${ep.episode} 集`
}

// 无播出信息时以文件大小代替
const episodeMeta = ep => {
  const items = [
    ep.airDate ? dayjs(ep.airDate).format('YYYY年M月D日') : '',
    ep.runtime > 0 ? `${ep.runtime}分钟` : ''
  ].filter(Boolean)
  return items.length || !ep.playItem ? items : [ep.playItem.formatSize]
}

const play = ep => {
  if (ep?.playItem) {
    playStartRef.value?.show(ep.playItem)
  }
}

const scrollEpisodes = direction => {
  const row = episodeRowRef.value
  row?.scrollBy({left: direction * row.clientWidth * 0.85, behavior: 'smooth'})
}

const updateEpisodeNav = () => {
  const row = episodeRowRef.value
  canScrollPrev.value = !!row && row.scrollLeft > 1
  canScrollNext.value = !!row && row.scrollLeft + row.clientWidth < row.scrollWidth - 1
}
useResizeObserver(episodeRowRef, updateEpisodeNav)

const goBack = () => {
  if (window.history.state?.back) {
    router.back()
    return
  }
  router.push('/subscriptions')
}

const refreshAni = () => {
  http.refreshAni(ani.value)
      .then(res => ElMessage.success(res.message))
}

const scrape = force => {
  http.scrape(force, ani.value)
      .then(res => ElMessage.success(res.message))
}

const measureOverview = () => {
  const el = overviewRef.value
  if (el && !overviewExpanded.value) {
    overviewOverflow.value = el.scrollHeight > el.clientHeight + 1
  }
}
useResizeObserver(overviewRef, measureOverview)

// 丢弃切换订阅后返回的旧响应
let loadSeq = 0
const load = async () => {
  const id = route.params.id
  if (!id) {
    return
  }
  const seq = ++loadSeq
  loading.value = true
  let error = ''
  const data = await http.aniDetail(id)
      .then(res => res.data)
      .catch(e => {
        error = e.message || '加载失败'
      })
  if (seq !== loadSeq) {
    return
  }
  if (data) {
    detail.value = data
  }
  loadError.value = error
  loading.value = false
}

watch(() => route.params.id, id => {
  if (!id) {
    return
  }
  detail.value = {}
  overviewExpanded.value = false
  overviewOverflow.value = false
  scrollbarRef.value?.setScrollTop(0)
  load()
}, {immediate: true})
</script>

<style scoped>
.detail-page {
  position: relative;
  height: 100%;
  overflow: hidden;
  isolation: isolate;
}

/* 铺满视口，延伸到透明侧边栏下方 */
.detail-backdrop {
  position: fixed;
  inset: 0;
  z-index: -2;
  background-position: center 25%;
  background-size: cover;
}

.detail-backdrop.is-blurred {
  filter: blur(40px) saturate(1.2);
  transform: scale(1.2);
}

.detail-scrim {
  position: fixed;
  inset: 0;
  z-index: -1;
  background: linear-gradient(
      180deg,
      color-mix(in srgb, var(--body-background-color) 68%, transparent) 0%,
      color-mix(in srgb, var(--body-background-color) 82%, transparent) 60%,
      var(--body-background-color) 100%
  );
}

.detail-scroll {
  height: 100%;
}

.detail-content {
  padding-top: 16px;
  padding-bottom: 32px;
}

.detail-topbar {
  min-height: 48px;
  margin-bottom: 20px;
  display: flex;
  align-items: center;
  gap: 16px;
}

.detail-logo {
  max-width: min(240px, 40vw);
  max-height: 44px;
  object-fit: contain;
}

.detail-round-btn {
  width: 44px;
  height: 44px;
  flex-shrink: 0;
  border: none;
  border-radius: 50%;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  font-size: 18px;
  color: var(--el-text-color-primary);
  background: color-mix(in srgb, var(--el-text-color-primary) 12%, transparent);
  cursor: pointer;
  transition: background-color 0.18s ease;
}

.detail-round-btn:hover {
  background: color-mix(in srgb, var(--el-text-color-primary) 22%, transparent);
}

.detail-round-btn:focus-visible,
.detail-icon-btn:focus-visible,
.detail-play-btn:focus-visible,
.detail-more:focus-visible,
.episode-card:focus-visible,
.episode-nav:focus-visible {
  outline: 2px solid var(--el-color-primary);
  outline-offset: 2px;
}

.detail-hero {
  display: grid;
  grid-template-columns: clamp(180px, 20vw, 300px) minmax(0, 1fr);
  gap: clamp(20px, 3vw, 44px);
  align-items: start;
}

.detail-poster {
  width: 100%;
  height: auto;
  aspect-ratio: 2 / 3;
  border-radius: var(--app-card-radius);
  overflow: hidden;
  display: flex;
  align-items: center;
  justify-content: center;
  background: var(--el-fill-color);
  box-shadow: 0 20px 48px rgba(0, 0, 0, 0.35);
}

.detail-poster img {
  width: 100%;
  height: 100%;
  display: block;
  object-fit: cover;
}

.detail-poster-empty {
  font-size: 40px;
  color: var(--el-text-color-placeholder);
}

.detail-info {
  min-width: 0;
  padding-top: 4px;
}

.detail-title-row {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
}

.detail-title {
  margin: 0 6px 0 0;
  font-size: clamp(24px, 2.6vw, 36px);
  font-weight: 700;
  line-height: 1.25;
  color: var(--el-text-color-primary);
}

.detail-icon-btn {
  width: 32px;
  height: 32px;
  border: none;
  border-radius: 8px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  font-size: 17px;
  color: var(--el-text-color-regular);
  background: transparent;
  cursor: pointer;
  transition: background-color 0.18s ease, color 0.18s ease;
}

.detail-icon-btn:hover {
  color: var(--el-text-color-primary);
  background: color-mix(in srgb, var(--el-text-color-primary) 10%, transparent);
}

.detail-meta {
  margin-top: 12px;
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px 18px;
  font-size: 15px;
  font-variant-numeric: tabular-nums;
  color: var(--el-text-color-regular);
}

.detail-score {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  font-weight: 600;
  color: var(--el-text-color-primary);
}

.detail-score-star {
  color: #f5a524;
}

.detail-actions {
  margin-top: 24px;
  display: flex;
  align-items: center;
  gap: 12px;
}

.detail-play-btn {
  height: 48px;
  padding: 0 26px 0 20px;
  border: none;
  border-radius: 999px;
  display: inline-flex;
  align-items: center;
  gap: 6px;
  font-size: 16px;
  font-weight: 600;
  color: var(--body-background-color);
  background: var(--el-text-color-primary);
  cursor: pointer;
  transition: transform 0.18s ease, opacity 0.18s ease;
}

.detail-play-btn .el-icon {
  font-size: 22px;
}

.detail-play-btn:hover:not(:disabled) {
  transform: scale(1.03);
}

.detail-play-btn:disabled {
  opacity: 0.45;
  cursor: not-allowed;
}

.detail-overview {
  max-width: 960px;
  margin: 24px 0 0;
  display: -webkit-box;
  -webkit-box-orient: vertical;
  -webkit-line-clamp: 3;
  line-clamp: 3;
  overflow: hidden;
  white-space: pre-line;
  font-size: 15px;
  line-height: 1.8;
  color: var(--el-text-color-regular);
}

.detail-overview.is-expanded {
  display: block;
  -webkit-line-clamp: unset;
  line-clamp: unset;
}

.detail-more {
  margin-top: 6px;
  padding: 0;
  border: none;
  background: none;
  font-size: 14px;
  font-weight: 600;
  color: var(--el-text-color-primary);
  cursor: pointer;
}

.detail-more:hover {
  color: var(--el-color-primary);
}

.detail-season {
  margin-top: clamp(32px, 6vh, 72px);
}

.detail-season-title {
  margin: 0 0 14px;
  font-size: 20px;
  font-weight: 700;
  color: var(--el-text-color-primary);
}

.episode-scroller {
  --episode-width: clamp(220px, 24vw, 340px);
  position: relative;
}

.episode-row {
  padding: 2px;
  display: grid;
  grid-auto-flow: column;
  grid-auto-columns: var(--episode-width);
  gap: 20px;
  overflow-x: auto;
  scroll-snap-type: x proximity;
  scroll-padding-inline: 2px;
  scrollbar-width: none;
  --fade-start: 0px;
  --fade-end: 0px;
  mask-image: linear-gradient(
      90deg,
      transparent 0,
      #000 var(--fade-start),
      #000 calc(100% - var(--fade-end)),
      transparent 100%
  );
}

.episode-row::-webkit-scrollbar {
  display: none;
}

/* 可滚动一侧边缘渐隐，提示还有内容并为翻页按钮让出位置 */
.episode-scroller.can-prev .episode-row {
  --fade-start: 64px;
}

.episode-scroller.can-next .episode-row {
  --fade-end: 64px;
}

/* 半透明小按钮，位于渐隐边缘内，悬停剧集区域时显示 */
.episode-nav {
  position: absolute;
  top: calc(2px + var(--episode-width) * 9 / 32);
  z-index: 1;
  width: 36px;
  height: 36px;
  border: 1px solid var(--app-border-hover);
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 16px;
  color: var(--el-text-color-primary);
  background: color-mix(in srgb, var(--body-background-color) 55%, transparent);
  backdrop-filter: blur(10px) saturate(140%);
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.18);
  cursor: pointer;
  opacity: 0;
  pointer-events: none;
  transform: translateY(-50%);
  transition: opacity 0.18s ease, background-color 0.18s ease;
}

.episode-nav.is-prev {
  left: 6px;
}

.episode-nav.is-next {
  right: 6px;
}

.episode-scroller:hover .episode-nav,
.episode-scroller:focus-within .episode-nav {
  opacity: 1;
  pointer-events: auto;
}

.episode-nav:hover {
  background: color-mix(in srgb, var(--body-background-color) 85%, transparent);
}

.episode-card {
  min-width: 0;
  border-radius: 10px;
  scroll-snap-align: start;
}

.episode-card.is-playable {
  cursor: pointer;
}

.episode-thumb {
  position: relative;
  aspect-ratio: 16 / 9;
  border-radius: 10px;
  overflow: hidden;
  display: flex;
  align-items: center;
  justify-content: center;
  background: color-mix(in srgb, var(--el-text-color-primary) 8%, transparent);
}

.episode-thumb img {
  width: 100%;
  height: 100%;
  display: block;
  object-fit: cover;
  transition: transform 0.3s ease;
}

.episode-card:not(.is-playable) .episode-thumb img {
  opacity: 0.5;
}

.episode-card.is-playable:hover .episode-thumb img {
  transform: scale(1.04);
}

.episode-thumb-empty {
  font-size: 28px;
  font-weight: 700;
  letter-spacing: 0.04em;
  font-variant-numeric: tabular-nums;
  color: var(--el-text-color-placeholder);
}

.episode-play-icon {
  position: absolute;
  inset: 0;
  width: 48px;
  height: 48px;
  margin: auto;
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 26px;
  color: #ffffff;
  background: rgba(0, 0, 0, 0.55);
  backdrop-filter: blur(6px);
  opacity: 0;
  transform: scale(0.9);
  transition: opacity 0.18s ease, transform 0.18s ease;
}

.episode-card.is-playable:hover .episode-play-icon,
.episode-card.is-playable:focus-visible .episode-play-icon {
  opacity: 1;
  transform: scale(1);
}

.episode-badge {
  position: absolute;
  left: 8px;
  top: 8px;
  padding: 2px 8px;
  border-radius: 999px;
  font-size: 11px;
  color: #ffffff;
  background: rgba(0, 0, 0, 0.6);
}

.episode-title {
  margin-top: 10px;
  overflow: hidden;
  white-space: nowrap;
  text-overflow: ellipsis;
  font-size: 15px;
  font-weight: 600;
  color: var(--el-text-color-primary);
}

.episode-meta {
  margin-top: 4px;
  display: flex;
  flex-wrap: wrap;
  gap: 4px 12px;
  font-size: 13px;
  font-variant-numeric: tabular-nums;
  color: var(--el-text-color-secondary);
}

.episode-overview {
  margin: 6px 0 0;
  display: -webkit-box;
  -webkit-box-orient: vertical;
  -webkit-line-clamp: 3;
  line-clamp: 3;
  overflow: hidden;
  font-size: 13px;
  line-height: 1.6;
  color: var(--el-text-color-regular);
}

.detail-empty {
  padding: 32px 0;
  font-size: 14px;
  color: var(--el-text-color-secondary);
}

.sk-title,
.sk-meta,
.sk-play,
.sk-line {
  display: block;
}

.sk-title {
  width: 40%;
  height: 36px;
}

.sk-meta {
  width: 55%;
  margin-top: 16px;
}

.sk-play {
  width: 132px;
  height: 48px;
  margin-top: 24px;
  border-radius: 999px;
}

.sk-line {
  width: 90%;
  margin-top: 12px;
}

.sk-line:last-child {
  width: 60%;
}

@media (hover: none) {
  .episode-nav {
    display: none;
  }

  .episode-play-icon {
    width: 40px;
    height: 40px;
    font-size: 22px;
    opacity: 1;
    transform: none;
  }
}

@media (max-width: 800px) {
  .detail-content {
    padding-top: 12px;
  }

  .detail-hero {
    grid-template-columns: minmax(0, 1fr);
  }

  .detail-poster {
    width: min(48vw, 200px);
    justify-self: center;
  }

  .detail-title {
    font-size: 24px;
  }

  .episode-scroller {
    --episode-width: 75vw;
  }

  .episode-row {
    gap: 14px;
  }
}

@media (prefers-reduced-motion: reduce) {
  .episode-thumb img,
  .episode-play-icon,
  .episode-nav,
  .detail-play-btn {
    transition: none;
  }
}
</style>
