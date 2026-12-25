<script setup lang="ts">
import { languageTag } from "./i18n";

import { t } from "./i18n";

import { reactive, ref } from "vue";
import Modal from "./Modal.vue";
import AuditChanges from "./AuditChanges.vue";
import {
  api,
  rights,
  message,
  type Entity,
  type Kind,
  type Schema,
  type Permission,
} from "./api";
const props = defineProps<{
  item: Entity | null;
  kind: Kind;
  roles: Schema["Role"][];
  writable: boolean;
}>();
const emit = defineEmits(["close", "saved"]);
const { item, kind } = props;
const name = ref(item?.name || ""),
  active = ref(item && "active" in item ? item.active : true);
const email = ref(item && "email" in item ? item.email : ""),
  password = ref("");
const assigned = ref(item && "roles" in item ? [...item.roles] : []);
const permissions = ref<Permission[]>(
  item && "permissions" in item ? [...item.permissions] : [],
);
const defaults = {
  description: "",
  currency: "RUB",
  timezone: "Europe/Moscow",
  width: 297,
  height: 420,
  pages: 8,
  margin: 10,
  bleed: 3,
  prefix: "№",
};
const pub = reactive({ ...defaults });
if (item && "width" in item) {
  const { name, active, version, id, ...settings } = item;
  Object.assign(pub, settings);
}
const titles = {
  publications: [t("admin.new_publication"), t("admin.publication_settings")],
  users: [t("admin.new_employee"), t("admin.employee_details")],
  roles: [t("admin.new_role"), t("admin.role_settings")],
  audit: ["", t("admin.audit_entry")],
};
const busy = ref(false),
  error = ref("");
const zones = ["UTC", ...Intl.supportedValuesOf("timeZone")];
const permissionGroups = [
  {
    title: t("admin.staff_and_access"),
    prefixes: ["users.", "roles.", "audit."],
  },
  {
    title: t("admin.publications_and_issues"),
    prefixes: ["publications.", "issues."],
  },
  {
    title: t("admin.customers_and_orders"),
    prefixes: ["customers.", "orders."],
  },
  {
    title: t("admin.blocks_and_prices"),
    prefixes: ["catalog.", "blocks.", "tariffs."],
  },
  { title: t("common.payments"), prefixes: ["payments."] },
];
function groupRights(prefixes: string[]) {
  return (Object.entries(rights) as [Permission, string][]).filter(([key]) =>
    prefixes.some((prefix) => key.startsWith(prefix)),
  );
}
const version = item && "version" in item ? item.version : undefined;
async function save() {
  if (!props.writable) return;
  if (kind === "users" && !assigned.value.length) {
    error.value = t("admin.assign_at_least_one_role");
    return;
  }
  if (
    kind === "publications" &&
    2 * pub.margin >= Math.min(pub.width, pub.height)
  ) {
    error.value = t("admin.margins_occupy_the_entire_page");
    return;
  }
  const common = { name: name.value, version };
  const input =
    kind === "roles"
      ? { ...common, permissions: permissions.value }
      : kind === "users"
        ? {
            ...common,
            email: email.value,
            roles: assigned.value,
            active: active.value,
            password: password.value,
          }
        : { ...common, ...pub, active: active.value };
  busy.value = true;
  try {
    await api.save(kind, item?.id || "", input);
    emit("saved");
  } catch (e) {
    error.value = message(e);
  } finally {
    busy.value = false;
  }
}
</script>
<template>
  <Modal
    :title="titles[kind][item ? 1 : 0]"
    :busy="busy"
    :readonly="!writable"
    :error="error"
    @close="$emit('close')"
    @save="save"
  >
    <template v-if="item && 'action' in item">
      <b
        >{{ item.name }} ·
        {{ new Date(item.time).toLocaleString(languageTag()) }}</b
      >
      <AuditChanges :event="item" />
    </template>
    <template v-else>
      <label
        >{{ kind === "users" ? t("common.full_name") : t("common.name")
        }}<input required maxlength="80" v-model.trim="name"
      /></label>
      <template v-if="kind === 'users'">
        <label
          >{{ t("common.email")
          }}<input type="email" required autocomplete="off" v-model="email"
        /></label>
        <label
          >{{ item ? t("admin.reset_password") : t("common.password")
          }}<input
            type="password"
            autocomplete="new-password"
            :required="!item"
            minlength="12"
            :placeholder="
              item
                ? t('admin.leave_blank_to_keep_unchanged')
                : t('common.at_least_12_characters')
            "
            v-model="password"
        /></label>
        <h3>{{ t("admin.roles") }}</h3>
        <label class="choice" v-for="role in roles" :key="role.id"
          ><input type="checkbox" v-model="assigned" :value="role.id" />{{
            role.name
          }}</label
        >
      </template>
      <template v-if="kind === 'roles'">
        <h3>{{ t("common.permissions") }}</h3>
        <p class="field-help">
          {{ t("admin.select_the_actions_available_to_staff") }}
        </p>
        <fieldset
          v-for="group in permissionGroups"
          :key="group.title"
          class="permission-group"
        >
          <legend>{{ group.title }}</legend>
          <label
            v-for="[key, label] in groupRights(group.prefixes)"
            :key="key"
            class="choice"
          >
            <input type="checkbox" v-model="permissions" :value="key" />{{
              label
            }}
          </label>
        </fieldset>
      </template>
      <template v-if="kind === 'publications'">
        <label
          >{{ t("common.description")
          }}<textarea
            rows="2"
            maxlength="1500"
            v-model="pub.description"
          ></textarea>
        </label>
        <div class="grid">
          <label
            >{{ t("common.timezone")
            }}<input
              required
              list="zones"
              :aria-label="t('common.timezone')"
              aria-describedby="zone-help"
              v-model="pub.timezone"
            /><datalist id="zones">
              <option v-for="zone in zones" :key="zone">
                {{ zone }}
              </option></datalist
            ><small id="zone-help" class="field-help">{{
              t("admin.issue_dates_and_deadlines_are_displayed")
            }}</small></label
          >
          <label
            >{{ t("common.iso_currency")
            }}<input
              required
              maxlength="3"
              pattern="[A-Za-z]{3}"
              :aria-label="t('common.iso_currency')"
              aria-describedby="currency-help"
              v-model="pub.currency"
            /><small id="currency-help" class="field-help">{{
              t("admin.currency_for_this_publication_s_tariffs")
            }}</small></label
          >
          <label
            >{{ t("common.number_prefix")
            }}<input
              maxlength="16"
              :aria-label="t('common.number_prefix')"
              aria-describedby="prefix-help"
              v-model="pub.prefix"
            /><small id="prefix-help" class="field-help">{{
              t("admin.added_before_the_issue_number_for")
            }}</small></label
          >
          <label
            >{{ t("common.number_of_pages")
            }}<input
              type="number"
              required
              min="1"
              max="1000"
              :aria-label="t('common.number_of_pages')"
              aria-describedby="pages-help"
              v-model.number="pub.pages"
            /><small id="pages-help" class="field-help">{{
              t("admin.default_number_of_pages_in_a")
            }}</small></label
          >
        </div>
        <h3>
          {{ t("admin.page_format") }}
          {{
            pub.width > pub.height
              ? t("admin.landscape")
              : pub.width === pub.height
                ? t("admin.square")
                : t("admin.portrait")
          }}
        </h3>
        <div class="grid">
          <label
            >{{ t("common.width_mm")
            }}<input
              required
              type="number"
              min="50"
              max="2000"
              v-model.number="pub.width"
          /></label>
          <label
            >{{ t("common.height_mm")
            }}<input
              required
              type="number"
              min="50"
              max="2000"
              v-model.number="pub.height"
          /></label>
          <label
            >{{ t("common.margins_mm")
            }}<input
              required
              type="number"
              min="0"
              :aria-label="t('common.margins_mm')"
              aria-describedby="margin-help"
              v-model.number="pub.margin"
            /><small id="margin-help" class="field-help">{{
              t("admin.inset_from_each_edge_of_the")
            }}</small></label
          >
          <label
            >{{ t("common.bleed_mm")
            }}<input
              required
              type="number"
              min="0"
              max="30"
              :aria-label="t('common.bleed_mm')"
              aria-describedby="bleed-help"
              v-model.number="pub.bleed"
            /><small id="bleed-help" class="field-help">{{
              t("admin.image_extension_beyond_the_trim_edge")
            }}</small></label
          >
        </div>
      </template>
      <label v-if="kind !== 'roles'"
        >{{ t("common.status")
        }}<select v-model="active">
          <option :value="true">
            {{
              kind === "users"
                ? t("admin.access_granted")
                : t("common.active_2")
            }}
          </option>
          <option :value="false">
            {{ kind === "users" ? t("admin.blocked") : t("common.archived_2") }}
          </option>
        </select></label
      >
    </template></Modal
  >
</template>
