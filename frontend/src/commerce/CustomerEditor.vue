<script setup lang="ts">
import { t } from "../i18n";

import { ref, watch, nextTick } from "vue";
import { can, message, type Schema } from "../api";
import { commerce, type Customer } from "./service";
import Modal from "../Modal.vue";
const props = defineProps<{ customer: Customer | null }>();
const emit = defineEmits<{ saved: [c: Customer]; close: [] }>();
const { id, ...initial } = props.customer ?? {
  id: "",
  name: "",
  kind: "person" as const,
  version: 0,
  phone: "",
  email: "",
  legalName: "",
  taxId: "",
  registration: "",
  address: "",
  notes: "",
  active: true,
  tags: [],
};
const form = ref<Schema["CustomerInput"]>({ ...initial });
const tags = ref(initial.tags.join(", ")),
  busy = ref(false),
  error = ref(""),
  matches = ref<Customer[]>([]),
  warning = ref<HTMLElement>();
watch(
  [form, tags],
  () => {
    matches.value = [];
    error.value = "";
  },
  { deep: true },
);
async function save() {
  busy.value = true;
  error.value = "";
  try {
    const clean = tags.value
      .split(",")
      .map((t) => t.trim())
      .filter(Boolean);
    if (
      clean.length > 20 ||
      clean.some((t) => t.length > 40) ||
      new Set(clean.map((t) => t.toLowerCase())).size !== clean.length
    ) {
      error.value = t("customers.up_to_20_distinct_tags_of");
      return;
    }
    const res = await commerce.saveCustomer(id, {
      ...form.value,
      tags: clean,
      acknowledge: matches.value.length > 0,
    });
    if (res.customer) {
      emit("saved", res.customer);
      return;
    }
    matches.value = res.duplicates;
    await nextTick();
    warning.value?.scrollIntoView({ block: "center" });
  } catch (e) {
    error.value = message(e);
  } finally {
    busy.value = false;
  }
}
</script>
<template>
  <Modal
    :title="id ? t('customers.customer_details') : t('customers.new_customer')"
    :readonly="!can('customers.manage')"
    :busy="busy"
    :error="error"
    :submit-label="
      matches.length ? t('customers.save_separately') : t('common.save')
    "
    @close="emit('close')"
    @save="save"
  >
    <RouterLink
      class="action-link"
      v-if="id && (can('payments.read') || can('payments.manage'))"
      :to="{ path: '/payments', query: { customerId: id } }"
      >{{ t("common.payments") }}</RouterLink
    >
    <div class="grid">
      <label
        >{{ t("customers.type")
        }}<select v-model="form.kind">
          <option value="person">{{ t("customers.individual") }}</option>
          <option value="organization">
            {{ t("customers.organization") }}
          </option>
        </select></label
      >
      <label
        >{{ t("common.status")
        }}<select v-model="form.active">
          <option :value="true">{{ t("common.active") }}</option>
          <option :value="false">{{ t("common.archived_2") }}</option>
        </select></label
      >
    </div>
    <label
      >{{
        form.kind === "person"
          ? t("customers.full_name")
          : t("customers.customer_name")
      }}<input required maxlength="160" v-model="form.name"
    /></label>
    <label v-if="form.kind === 'organization' || form.legalName"
      >{{ t("customers.legal_name")
      }}<input maxlength="240" v-model="form.legalName"
    /></label>
    <div class="grid">
      <label
        >{{ t("customers.phone")
        }}<input type="tel" maxlength="40" v-model="form.phone" /></label
      ><label
        >{{ t("common.email")
        }}<input type="email" maxlength="254" v-model="form.email"
      /></label>
    </div>
    <label
      >{{ t("customers.email_address")
      }}<input maxlength="500" v-model="form.address"
    /></label>
    <div class="grid">
      <label
        >{{ t("customers.tax_id")
        }}<input maxlength="64" v-model="form.taxId" /></label
      ><label
        >{{ t("customers.registration_number")
        }}<input maxlength="64" v-model="form.registration"
      /></label>
    </div>
    <label
      >{{ t("customers.tags_separated_by_commas")
      }}<input
        v-model="tags"
        :placeholder="t('customers.retail_regular_customer')"
    /></label>
    <label
      >{{ t("common.internal_notes")
      }}<textarea rows="3" maxlength="3000" v-model="form.notes" />
    </label>
    <div v-if="matches.length" ref="warning" class="duplicate" role="alert">
      <b>{{ t("customers.possible_duplicates") }}</b>
      <p>
        {{ t("customers.review_matches_save_separately_keeps_the") }}
      </p>
      <div v-for="c in matches" :key="c.id">
        <strong
          >{{ c.name }}{{ c.active ? "" : t("customers.archived") }}</strong
        >
        <div>
          {{
            [c.legalName, c.phone, c.email, c.taxId, c.registration]
              .filter(Boolean)
              .join(" · ")
          }}
        </div>
      </div>
    </div>
  </Modal>
</template>
