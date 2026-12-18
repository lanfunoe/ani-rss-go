<template>
  <div class="app-shell">
    <aside class="app-nav" :class="{'is-transparent': route.meta.transparentNav}">
      <div class="app-brand">
        <img class="app-logo" src="/icon.svg" alt="ANI-RSS">
        <span>ANI-RSS</span>
      </div>
      <el-menu
          :default-active="`/${route.path.split('/')[1]}`"
          :ellipsis="false"
          class="app-menu"
          router>
        <el-menu-item index="/home">
          <el-icon>
            <Home/>
          </el-icon>
          <span>首页</span>
        </el-menu-item>
        <el-menu-item index="/subscriptions">
          <el-icon>
            <Bookmark/>
          </el-icon>
          <span>订阅</span>
        </el-menu-item>
        <el-menu-item index="/downloads">
          <el-icon>
            <Download/>
          </el-icon>
          <span>下载</span>
        </el-menu-item>
        <el-menu-item index="/logs">
          <el-icon>
            <FileAlt/>
          </el-icon>
          <span>日志</span>
        </el-menu-item>
        <el-menu-item index="/settings">
          <el-icon>
            <Cog/>
          </el-icon>
          <span>设置</span>
        </el-menu-item>
      </el-menu>
      <div class="app-nav-footer">
        <button
            class="theme-toggle-btn"
            type="button"
            :title="`当前：${currentThemeMode.tip}，点击切换`"
            @click="cycleThemeMode">
          <el-icon>
            <component :is="currentThemeMode.icon"/>
          </el-icon>
          <span>{{ currentThemeMode.label }}</span>
        </button>
      </div>
    </aside>
    <main class="app-main">
      <RouterView v-slot="{ Component }">
        <KeepAlive>
          <component :is="Component"/>
        </KeepAlive>
      </RouterView>
    </main>
    <!-- 登录后提示默认凭据，允许稍后处理，也可直接进入安全设置。 -->
    <el-dialog
        v-model="defaultLoginDialogVisible"
        append-to-body
        align-center
        center
        title="安全提醒"
        width="min(430px, calc(100vw - 32px))"
        :close-on-click-modal="false">
      <div class="default-login-body">
        <div class="default-login-hero">
          <span class="default-login-icon">
            <el-icon><Lock/></el-icon>
          </span>
          <div class="default-login-copy">
            <div class="default-login-title">请修改默认登录信息</div>
            <div class="default-login-desc">
              当前仍在使用默认用户名和密码，存在未授权访问风险。
            </div>
          </div>
        </div>

        <div class="default-login-tip">
          <span>请及时前往</span>
          <span class="default-login-path">设置 → 安全</span>
          <span>修改账号密码并保存设置</span>
        </div>
      </div>

      <template #footer>
        <div class="default-login-footer">
          <el-checkbox v-model="hideDefaultLoginReminder" class="default-login-preference">
            不再提醒
          </el-checkbox>
          <div class="default-login-actions">
            <el-button bg text @click="defaultLoginDialogVisible = false">稍后再说</el-button>
            <el-button type="primary" icon="Right" @click="openSecuritySettings">立即修改</el-button>
          </div>
        </div>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import {computed, markRaw, onMounted, ref} from "vue";
import {useLocalStorage} from "@vueuse/core";
import {RouterView, useRoute, useRouter} from "vue-router";
import {Lock} from "@element-plus/icons-vue";
import {Bookmark, Cog, Desktop, Download, FileAlt, Home, Moon, Sun} from "@vicons/fa";
import {initLayout, store} from "@/js/global.js";
import * as http from "@/js/http.js";

const route = useRoute()
const router = useRouter()
const themeModes = [
  {value: 'auto', label: '自动', tip: '跟随系统', icon: markRaw(Desktop)},
  {value: 'light', label: '浅色', tip: '浅色模式', icon: markRaw(Sun)},
  {value: 'dark', label: '深色', tip: '深色模式', icon: markRaw(Moon)}
]

const currentThemeMode = computed(() => {
  return themeModes.find(m => m.value === store.value) || themeModes[0]
})

const cycleThemeMode = () => {
  const idx = themeModes.findIndex(m => m.value === store.value)
  store.value = themeModes[(idx + 1) % themeModes.length].value
}
const defaultLoginDialogVisible = ref(false)
// 在当前浏览器持久化提醒偏好，刷新页面或重新登录后仍然生效。
const hideDefaultLoginReminder = useLocalStorage('hide-default-login-reminder', false)

/**
 * 未选择“不再提醒”时读取后端判断，页面内切换路由时不重复弹窗。
 */
const checkDefaultLogin = async () => {
  if (hideDefaultLoginReminder.value) {
    return
  }
  try {
    const res = await http.config()
    // 请求期间其他标签页也可能更新提醒偏好，展示前再次判断。
    defaultLoginDialogVisible.value = !hideDefaultLoginReminder.value && res.data?.login?.isDefault === true
  } catch {
    // 请求错误由接口层统一提示，避免影响主页面的正常展示。
  }
}

/**
 * 关闭提醒并定位到安全页签，复用现有账号密码修改及保存流程。
 */
const openSecuritySettings = () => {
  defaultLoginDialogVisible.value = false
  router.push({path: '/settings', query: {tab: 'security'}})
}

onMounted(() => {
  initLayout()
  checkDefaultLogin()
})
</script>

<style scoped>
.default-login-body {
  display: flex;
  flex-direction: column;
  gap: 12px;
  padding-top: 2px;
}

.default-login-hero {
  display: flex;
  align-items: flex-start;
  gap: 12px;
}

.default-login-icon {
  width: 40px;
  height: 40px;
  flex-shrink: 0;
  border-radius: 11px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  font-size: 19px;
  color: #f59e0b;
  background: rgba(245, 158, 11, 0.14);
  border: 1px solid rgba(245, 158, 11, 0.28);
}

.default-login-copy {
  min-width: 0;
}

.default-login-title {
  font-size: 14.5px;
  font-weight: 650;
  color: var(--el-text-color-primary);
  line-height: 1.35;
}

.default-login-desc {
  margin-top: 4px;
  font-size: 12.5px;
  line-height: 1.55;
  color: var(--el-text-color-secondary);
}

.default-login-tip {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 6px;
  padding: 10px 12px;
  border-radius: 10px;
  border: 1px solid var(--app-border);
  background: var(--el-fill-color-lighter);
  font-size: 12px;
  color: var(--el-text-color-regular);
}

.default-login-path {
  display: inline-flex;
  align-items: center;
  height: 21px;
  padding: 0 8px;
  border-radius: 6px;
  font-size: 11.5px;
  font-weight: 600;
  color: var(--el-color-primary);
  background: color-mix(in srgb, var(--el-color-primary) 13%, transparent);
  border: 1px solid color-mix(in srgb, var(--el-color-primary) 26%, transparent);
}

.default-login-footer {
  width: 100%;
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 10px;
  padding-top: 10px;
  border-top: 1px solid var(--app-border);
}

.default-login-preference {
  margin: 0;
}

.default-login-actions {
  display: inline-flex;
  align-items: center;
  gap: 8px;
}

.default-login-actions .el-button {
  margin-left: 0;
}

.app-shell {
  --nav-rail-width: 72px;
  --nav-expanded-width: 140px;
  width: 100%;
  height: 100%;
  display: flex;
  padding-left: var(--nav-rail-width);
  box-sizing: border-box;
}

/* 贴视口左侧，收起只显示图标，悬停展开 */
.app-nav {
  position: fixed;
  top: 0;
  bottom: 0;
  left: 0;
  z-index: 20;
  width: var(--nav-rail-width);
  overflow: hidden;
  display: flex;
  flex-direction: column;
  background: var(--app-nav-surface);
  backdrop-filter: blur(16px) saturate(140%);
  -webkit-backdrop-filter: blur(16px) saturate(140%);
  border-right: 1px solid var(--app-border);
  transition: width 0.2s ease, box-shadow 0.2s ease, background-color 0.2s ease;
}

/* 沉浸页面收起时半透明，透出页面背景 */
.app-nav.is-transparent:not(:hover, :has(:focus-visible)) {
  background: color-mix(in srgb, var(--body-background-color) 60%, transparent);
  backdrop-filter: none;
  -webkit-backdrop-filter: none;
  border-right-color: transparent;
}

.app-nav:hover,
.app-nav:has(:focus-visible) {
  width: var(--nav-expanded-width);
  background: var(--body-background-color);
  box-shadow: 8px 0 32px rgba(0, 0, 0, 0.28);
  transition-delay: 0.12s;
}

.app-brand span,
.app-menu :deep(.el-menu-item span),
.theme-toggle-btn span {
  white-space: nowrap;
  opacity: 0;
  transition: opacity 0.15s ease;
}

.app-nav:hover .app-brand span,
.app-nav:hover .theme-toggle-btn span,
.app-nav:hover :deep(.el-menu-item span),
.app-nav:has(:focus-visible) .app-brand span,
.app-nav:has(:focus-visible) .theme-toggle-btn span,
.app-nav:has(:focus-visible) :deep(.el-menu-item span) {
  opacity: 1;
  transition-delay: 0.16s;
}

.app-brand {
  height: 64px;
  flex-shrink: 0;
  display: flex;
  align-items: center;
  gap: 10px;
  padding-left: 21px;
  color: var(--el-text-color-primary);
  font-size: 16px;
  font-weight: 700;
  letter-spacing: 0.02em;
}

.app-logo {
  width: 30px;
  height: 30px;
  flex-shrink: 0;
}

.app-menu {
  flex: 1;
  min-height: 0;
  overflow-x: hidden;
  overflow-y: auto;
  border: 0;
  background: none;
  padding: 4px 0 12px;
}

.app-menu :deep(.el-menu-item) {
  height: 48px;
  margin: 4px 8px;
  padding: 0 0 0 19px !important;
  display: flex;
  align-items: center;
  justify-content: flex-start;
  gap: 14px;
  border-radius: 10px;
  color: var(--el-text-color-primary);
  font-size: 14px;
  font-weight: 500;
  transition: background-color 0.15s ease, color 0.15s ease;
}

.app-menu :deep(.el-menu-item .el-icon) {
  margin-right: 0;
  font-size: 18px;
  color: var(--el-text-color-primary);
  transition: color 0.15s ease;
}

.app-menu :deep(.el-menu-item:hover) {
  background-color: color-mix(in srgb, var(--el-text-color-primary) 14%, transparent);
}

.app-menu :deep(.el-menu-item.is-active) {
  color: #fff;
  font-weight: 600;
  background: var(--el-color-primary);
}

.app-menu :deep(.el-menu-item.is-active .el-icon) {
  color: #fff;
}

.app-nav-footer {
  padding: 8px;
}

.theme-toggle-btn {
  width: 100%;
  height: 48px;
  display: flex;
  align-items: center;
  gap: 14px;
  padding: 0 0 0 19px;
  border: 0;
  border-radius: 10px;
  background: none;
  color: var(--el-text-color-primary);
  font-size: 14px;
  font-weight: 500;
  cursor: pointer;
  transition: background-color 0.15s ease, color 0.15s ease;
}

.theme-toggle-btn .el-icon {
  font-size: 18px;
}

.theme-toggle-btn:hover {
  background: color-mix(in srgb, var(--el-text-color-primary) 14%, transparent);
}

.app-main {
  flex: 1;
  min-width: 0;
  height: 100%;
  overflow: hidden;
}

@media (max-width: 800px) {
  .app-shell {
    display: block;
    padding-left: 0;
    padding-bottom: calc(58px + env(safe-area-inset-bottom, 0px));
  }

  .app-nav,
  .app-nav:hover,
  .app-nav:has(:focus-visible) {
    position: fixed;
    top: auto;
    left: 0;
    bottom: 0;
    z-index: 10;
    width: 100%;
    overflow: visible;
    padding-bottom: env(safe-area-inset-bottom, 0px);
    border-right: none;
    border-top: 1px solid var(--app-border);
    box-shadow: none;
    transition: none;
  }

  .app-brand,
  .app-nav-footer {
    display: none;
  }

  .app-menu {
    flex: none;
    height: 58px;
    display: flex;
    justify-content: space-around;
    gap: 4px;
    padding: 4px;
    overflow: visible;
    box-sizing: border-box;
  }

  .app-menu :deep(.el-menu-item) {
    flex: 1;
    height: 50px;
    line-height: 1;
    display: flex;
    flex-direction: column;
    justify-content: center;
    gap: 4px;
    margin: 0;
    padding: 0 4px !important;
    border-radius: 10px;
    transition: color var(--el-transition-duration), background-color var(--el-transition-duration);
  }

  .app-menu :deep(.el-menu-item .el-icon) {
    margin: 0;
    font-size: 18px;
  }

  .app-menu :deep(.el-menu-item span) {
    font-size: 12px;
    opacity: 1;
  }

  .app-main {
    height: 100%;
  }
}
</style>
