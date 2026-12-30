<script setup lang="ts">
import { languageTag } from "./i18n";

import { t } from "./i18n";
import LanguagePicker from "./LanguagePicker.vue";

import { computed, ref, watch, nextTick } from "vue";
import { useRoute, useRouter } from "vue-router";
import {
  Newspaper,
  Users,
  ShieldCheck,
  History,
  LogOut,
  KeyRound,
  Plus,
  Search,
  RefreshCw,
  ChevronRight,
  Menu,
  BookOpen,
  ShoppingBag,
  CircleHelp,
  X,
} from "@lucide/vue";
import {
  api,
  can,
  message,
  rights,
  user,
  type Entity,
  type Kind,
  type Schema,
} from "./api";
import Planner from "./issues/Planner.vue";
import IssueLayout from "./layouts/IssueLayout.vue";
import Customers from "./commerce/Customers.vue";
import Orders from "./commerce/Orders.vue";
import Catalog from "./commerce/Catalog.vue";
import DesignEditor from "./layouts/DesignEditor.vue";
import { Palette } from "@lucide/vue";
import Monthly from "./issues/Monthly.vue";
import { Bell, House, ChartColumn } from "@lucide/vue";
import Payments from "./payments/Payments.vue";
import Help from "./help/Help.vue";
import { Wallet } from "@lucide/vue";
import "./commerce/commerce.css";
import { ContactRound, PanelsTopLeft, CalendarDays } from "@lucide/vue";
const planning = computed(
  () =>
    !!(
      can("publications.read") ||
      can("publications.manage") ||
      can("issues.manage")
    ),
);
const customers = computed(
  () => can("customers.read") || can("customers.manage"),
);
const ordersAccess = computed(() => can("orders.read") || can("orders.manage"));
const paymentsAccess = computed(
  () => can("payments.read") || can("payments.manage"),
);
const catalog = computed(
  () => can("catalog.read") || can("blocks.manage") || can("tariffs.manage"),
);
const special = computed(() => {
  if (planning.value && route.params.section === "dashboard")
    return t("desk.home");
  if (planning.value && route.params.section === "notifications")
    return t("desk.inbox");
  if (route.params.section === "help") return t("workspace.help");
  if (route.params.section === "customers" && customers.value)
    return t("common.customers");
  if (route.params.section === "catalog" && catalog.value)
    return t("common.blocks_and_tariffs");
  if (route.params.section === "orders" && ordersAccess.value)
    return t("common.orders");
  if (route.params.section === "payments" && paymentsAccess.value)
    return t("common.payments");
  if (route.params.section === "design" && planning.value)
    return t("design.title");
  if (route.params.section === "reports" && planning.value)
    return t("reports.title");
  if (route.params.section === "layout" && planning.value)
    return t("common.layout_and_pdf");
  if (showPlanner.value) return t("common.issues");
  return "";
});
const showPlanner = computed(
  () => route.params.section === "issues" && planning.value,
);
import { actions } from "./audit";
import Editor from "./Editor.vue";
import Account from "./Account.vue";
const route = useRoute(),
  router = useRouter();
const sections = [
  {
    id: "publications",
    title: t("workspace.publications"),
    icon: BookOpen,
    add: t("workspace.add_publication"),
    note: t("workspace.page_formats_print_settings_and_numbering"),
  },
  {
    id: "users",
    title: t("workspace.employees"),
    icon: Users,
    add: t("workspace.add_employee"),
    note: t("workspace.accounts_and_access_to_the_workspace"),
  },
  {
    id: "roles",
    title: t("workspace.roles_and_permissions"),
    icon: ShieldCheck,
    add: t("workspace.create_role"),
    note: t("workspace.permissions_from_all_assigned_roles_are"),
  },
  {
    id: "audit",
    title: t("workspace.audit_log"),
    icon: History,
    add: "",
    note: t("workspace.sign_ins_and_changes_to_editorial"),
  },
] as const;
const allowed = computed(() =>
  sections.filter((s) =>
    s.id === "audit"
      ? can("audit.read")
      : s.id === "publications"
        ? can("publications.read") || can("publications.manage")
        : can(s.id === "roles" ? "roles.manage" : "users.manage"),
  ),
);
const section = computed(
  () =>
    allowed.value.find((s) => s.id === route.params.section) ??
    allowed.value[0],
);
const writable = computed(
  () =>
    section.value &&
    section.value.id !== "audit" &&
    can(`${section.value.id}.manage`),
);
const list = ref<Entity[]>([]),
  roles = ref<Schema["Role"][]>([]);
const search = ref(""),
  next = ref(""),
  error = ref(""),
  notice = ref(""),
  busy = ref(false),
  menu = ref(false),
  account = ref(false),
  editing = ref<Entity | null>(),
  filter = ref("all");
const menuClose = ref<HTMLButtonElement>();
const menuButton = ref<HTMLButtonElement>();
const helpTopic = computed(() => {
  const section = String(route.params.section || "");
  return (
    (
      {
        publications: "publications",
        issues: "issues",
        catalog: "catalog",
        customers: "customers",
        orders: "orders",
        payments: "payments",
        users: "access",
        roles: "access",
        audit: "access",
      } as Record<string, string>
    )[section] || "start"
  );
});
watch(menu, async (open) => {
  await nextTick();
  if (open) menuClose.value?.focus();
  else menuButton.value?.focus();
});
let sequence = 0;
async function load(more = false) {
  if (!section.value || special.value) return;
  const seq = ++sequence,
    kind: Kind = section.value.id;
  busy.value = true;
  error.value = "";
  if (!more) {
    list.value = [];
    next.value = "";
  }
  try {
    const result = await api.list(
      kind,
      search.value,
      more ? next.value : "",
      filter.value,
    );
    const names = kind === "users" ? await api.roles() : [];
    if (seq !== sequence) return;
    roles.value = names;
    list.value.push(...result.items);
    next.value = result.nextCursor;
  } catch (e) {
    if (seq === sequence) error.value = message(e);
  } finally {
    if (seq === sequence) busy.value = false;
  }
}
watch(
  [() => route.params.section, section, special],
  ([id, s, active]) => {
    menu.value = false;
    search.value = "";
    notice.value = "";
    filter.value = "all";
    editing.value = undefined;
    sequence++;
    busy.value = false;
    error.value = "";
    if (active) return;
    if (s && id === s.id) {
      void load();
      return;
    }
    if (!id && planning.value) {
      const token = sequence;
      void api
        .list("publications", "", "")
        .then((result) => {
          if (token === sequence)
            void router.replace(
              result.items.length ? "/dashboard" : "/publications",
            );
        })
        .catch(() => {
          if (token === sequence) void router.replace("/issues");
        });
      return;
    }
    const fallback =
      s?.id ||
      (planning.value
        ? "issues"
        : customers.value
          ? "customers"
          : catalog.value
            ? "catalog"
            : ordersAccess.value
              ? "orders"
              : paymentsAccess.value
                ? "payments"
                : "help");
    void router.replace("/" + fallback);
  },
  { immediate: true },
);
const visible = list;
async function saved() {
  editing.value = undefined;
  notice.value = t("workspace.changes_saved");
  search.value = "";
  filter.value = "all";
  try {
    await api.me();
    await load();
  } catch (e) {
    error.value = message(e);
  }
}
const designEditor = ref<InstanceType<typeof DesignEditor>>();
const layoutEditor = ref<InstanceType<typeof IssueLayout>>();
async function logout() {
  if (designEditor.value && !designEditor.value.canLeave()) return;
  if (layoutEditor.value && !layoutEditor.value.canLeave()) return;
  try {
    await api.logout();
  } catch (e) {
    error.value = message(e);
  }
}
</script>
<template>
  <div class="shell" @keydown.esc="menu = false">
    <aside :class="{ open: menu }">
      <button
        ref="menuClose"
        class="menu-close"
        type="button"
        @click="menu = false"
      >
        <X />{{ t("workspace.close_menu") }}
      </button>
      <div class="brand"><Newspaper />PressDesk</div>
      <small>{{ t("workspace.workspace") }}</small>
      <nav>
        <div class="nav-group" v-if="planning">
          <RouterLink to="/dashboard" @click="menu = false"
            ><House />{{ t("desk.home") }}</RouterLink
          >
          <RouterLink to="/notifications" @click="menu = false"
            ><Bell />{{ t("desk.inbox") }}</RouterLink
          >
        </div>
        <div
          v-if="customers || ordersAccess || paymentsAccess"
          class="nav-group"
        >
          <span>{{ t("workspace.advertising_work") }}</span>
          <RouterLink v-if="customers" to="/customers" @click="menu = false"
            ><ContactRound />{{ t("common.customers") }}</RouterLink
          >
          <RouterLink v-if="ordersAccess" to="/orders" @click="menu = false"
            ><ShoppingBag />{{ t("common.orders") }}</RouterLink
          >
          <RouterLink v-if="paymentsAccess" to="/payments" @click="menu = false"
            ><Wallet />{{ t("common.payments") }}</RouterLink
          >
        </div>
        <div v-if="planning" class="nav-group">
          <span>{{ t("workspace.production") }}</span>
          <RouterLink to="/issues" @click="menu = false"
            ><CalendarDays />{{ t("common.issues") }}</RouterLink
          >
          <RouterLink to="/layout" @click="menu = false"
            ><PanelsTopLeft />{{ t("common.layout_and_pdf") }}</RouterLink
          >
          <RouterLink to="/design" @click="menu = false"
            ><Palette />{{ t("design.title") }}</RouterLink
          >
          <RouterLink to="/reports" @click="menu = false"
            ><ChartColumn />{{ t("reports.title") }}</RouterLink
          >
        </div>
        <div v-if="catalog || allowed.length" class="nav-group">
          <span>{{ t("workspace.settings_and_administration") }}</span>
          <RouterLink
            v-if="allowed.some((s) => s.id === 'publications')"
            to="/publications"
            @click="menu = false"
            ><BookOpen />{{ t("workspace.publications") }}</RouterLink
          >
          <RouterLink v-if="catalog" to="/catalog" @click="menu = false"
            ><PanelsTopLeft />{{ t("common.blocks_and_tariffs") }}</RouterLink
          >
          <RouterLink
            v-for="s in allowed.filter((s) => s.id !== 'publications')"
            :key="s.id"
            :to="'/' + s.id"
            @click="menu = false"
            ><component :is="s.icon" />{{ s.title }}</RouterLink
          >
        </div>
        <div class="nav-group">
          <RouterLink to="/help" @click="menu = false"
            ><CircleHelp />{{ t("workspace.help") }}</RouterLink
          >
        </div>
      </nav>
      <div class="profile">
        <b>{{ user?.name }}</b><span>{{ user?.email }}</span
        ><button
          @click="
            account = true;
            menu = false;
          "
        >
          <KeyRound />{{ t("workspace.change_password") }}</button
        ><button @click="logout">
          <LogOut />{{ t("workspace.sign_out") }}
        </button>
      </div>
    </aside>
    <button
      v-if="menu"
      class="shade"
      :aria-label="t('workspace.close_menu')"
      @click="menu = false"
    ></button>
    <main>
      <header>
        <button
          ref="menuButton"
          class="icon mobile"
          :aria-label="t('workspace.menu')"
          @click="menu = true"
        >
          <Menu />
        </button>
        <div class="breadcrumb">
          {{ t("common.editorial") }} <ChevronRight />
          {{ special || section?.title || t("workspace.profile") }}
        </div>
        <RouterLink
          v-if="route.params.section !== 'help'"
          class="header-help"
          :to="{ path: '/help', query: { topic: helpTopic } }"
          :aria-label="t('workspace.help')"
          :title="t('workspace.help')"
          ><CircleHelp
        /></RouterLink>
        <LanguagePicker /><span class="avatar">{{
          user?.name.slice(0, 1)
        }}</span>
      </header>
      <Orders v-if="special === t('common.orders')" /><Customers
        v-else-if="special === t('common.customers')"
      /><Payments v-else-if="special === t('common.payments')" /><Catalog
        v-else-if="special === t('common.blocks_and_tariffs')"
      /><DesignEditor
        ref="designEditor"
        v-else-if="planning && route.params.section === 'design'"
      /><Planner v-else-if="showPlanner" /><Monthly
        v-else-if="
          planning &&
          (route.params.section === 'dashboard' ||
            route.params.section === 'notifications' ||
            route.params.section === 'reports' ||
            (route.params.section === 'layout' && !route.query.issue))
        "
        :key="String(route.params.section)"
        :reports="route.params.section === 'reports'"
      /><IssueLayout
        ref="layoutEditor"
        v-else-if="route.params.section === 'layout' && planning"
        :key="String(route.query.issue || '')"
      /><Help v-else-if="route.params.section === 'help'" />
      <article v-else-if="section">
        <div class="heading">
          <div>
            <h1>{{ section.title }}</h1>
            <p>{{ section.note }}</p>
          </div>
          <button
            v-if="writable"
            :disabled="busy"
            class="primary"
            @click="editing = null"
          >
            <Plus />{{ section.add }}
          </button>
        </div>
        <div class="tools">
          <form class="field" @submit.prevent="load()">
            <input
              v-model="search"
              :aria-label="t('common.search')"
              :placeholder="
                section.id === 'users'
                  ? t('workspace.name_or_email')
                  : t('workspace.search_by_name')
              "
              @input="notice = ''"
            /><button><Search />{{ t("common.find") }}</button>
          </form>
          <select
            v-if="['publications', 'users'].includes(section.id)"
            v-model="filter"
            @change="load()"
            :aria-label="t('common.status')"
          >
            <option value="all">{{ t("common.all_statuses") }}</option>
            <option value="active">{{ t("common.active_3") }}</option>
            <option value="inactive">
              {{
                section.id === "users"
                  ? t("workspace.blocked")
                  : t("common.archived_2")
              }}
            </option>
          </select>
          <button
            class="icon"
            :aria-label="t('common.refresh')"
            @click="load()"
          >
            <RefreshCw />
          </button>
        </div>
        <p role="status" v-if="notice">{{ notice }}</p>
        <div class="sheet">
          <div class="empty" v-if="!visible.length && !busy && !error">
            <component :is="section.icon" />
            <h2>
              {{
                search || filter !== "all"
                  ? t("common.no_matches")
                  : section.id === "publications"
                    ? t("workspace.no_publications_yet")
                    : t("workspace.empty_list")
              }}
            </h2>
            <p
              v-if="
                section.id === 'publications' && !search && filter === 'all'
              "
            >
              {{
                writable
                  ? t("workspace.add_the_first_publication_and_specify")
                  : t("workspace.publications_will_appear_here_after_an")
              }}
            </p>
            <button
              v-if="search || filter !== 'all'"
              @click="
                search = '';
                filter = 'all';
                load();
              "
            >
              {{ t("common.clear_filters") }}
            </button>
          </div>
          <button
            class="line"
            v-for="item in visible"
            :key="item.id"
            @click="editing = item"
          >
            <template v-if="'width' in item"
              ><span class="paper"><Newspaper /></span>
              <div>
                <b>{{ item.name }}</b><span
                  >{{ item.timezone }} · {{ item.currency }}</span
                >
              </div>
              <div>
                {{ item.width }} × {{ item.height }} {{ t("common.mm")
                }}<span>{{ item.pages }} {{ t("workspace.pp") }}</span>
              </div></template
            >
            <template v-else-if="'email' in item"
              ><span class="avatar">{{ item.name[0] }}</span>
              <div>
                <b>{{ item.name }}</b><span>{{ item.email }}</span>
              </div>
              <div>
                {{
                  roles
                    .filter((r) => item.roles.includes(r.id))
                    .map((r) => r.name)
                    .join(", ")
                }}
              </div></template
            >
            <template v-else-if="'permissions' in item"
              ><ShieldCheck />
              <div>
                <b>{{ item.name }}</b><span>{{
                  item.permissions.map((p) => rights[p]).join(" · ") ||
                  t("common.no_permissions")
                }}</span>
              </div></template
            >
            <template v-else
              ><History />
              <div>
                <b>{{
                  actions[item.action] || t("common.system_action")
                }}</b><span>{{ item.name }}</span>
              </div>
              <div>
                {{ new Date(item.time).toLocaleString(languageTag()) }}
              </div></template
            >
            <em v-if="'active' in item" :class="{ off: !item.active }">{{
              item.active
                ? t("common.active_2")
                : section.id === "users"
                  ? t("workspace.blocked_2")
                  : t("common.archived_2")
            }}</em><ChevronRight />
          </button>
          <p v-if="busy" class="center">{{ t("common.loading") }}</p>
          <button v-if="next && !busy" @click="load(true)">
            {{ t("common.show_more") }}
          </button>
        </div>
        <Editor
          v-if="editing !== undefined"
          :kind="section.id"
          :item="editing"
          :roles="roles"
          :writable="!!writable"
          @close="editing = undefined"
          @saved="saved"
        />
      </article>
      <article v-else>
        <h1>{{ t("workspace.no_available_sections") }}</h1>
        <p>
          {{ t("workspace.contact_the_editorial_administrator_to_request") }}
        </p>
      </article>
      <p role="alert" v-if="error">{{ error }}</p>
      <Account v-if="account" @close="account = false" />
    </main>
  </div>
</template>
