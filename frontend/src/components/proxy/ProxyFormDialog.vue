<template>
  <v-dialog :model-value="show" @update:model-value="$emit('update:show', $event)" max-width="600px" persistent>
    <v-card>
      <v-card-title>
        <v-icon left>mdi-server-plus</v-icon>
        {{ editingProxy ? 'Edit Proxy' : 'Create New Proxy' }}
      </v-card-title>

      <v-card-text>
        <v-form ref="formRef" v-model="formValid">
          <v-row>
            <v-col cols="12">
              <v-text-field
                v-model="form.name"
                label="Proxy Name"
                variant="outlined"
                density="compact"
                :rules="[v => !!v || 'Name is required']"
                required
              />
            </v-col>

            <v-col cols="12">
              <v-text-field
                v-model="form.domain"
                label="Domain"
                variant="outlined"
                density="compact"
                placeholder="example.com"
                :rules="[v => !!v || 'Domain is required']"
                required
              />
            </v-col>

            <v-col cols="12">
              <v-text-field
                v-model="form.target_url"
                label="Target URL"
                variant="outlined"
                density="compact"
                placeholder="http://localhost:3000"
                :rules="[v => !!v || 'Target URL is required']"
                required
              />
            </v-col>

            <v-col cols="12">
              <div class="d-flex align-center mb-2">
                <v-switch
                  v-model="form.ssl_enabled"
                  :label="sslSwitchLabel"
                  color="primary"
                  hide-details
                  class="mr-2"
                />
                <v-chip
                  v-if="existingCertificate"
                  color="success"
                  size="small"
                  variant="flat"
                  prepend-icon="mdi-certificate"
                >
                  Certificate Exists
                </v-chip>
              </div>
              <v-alert
                v-if="form.ssl_enabled"
                type="info"
                variant="tonal"
                density="compact"
                class="mt-2"
              >
                <template v-slot:prepend>
                  <v-icon>mdi-information</v-icon>
                </template>
                <div class="text-caption">
                  <span v-if="existingCertificate">
                    An existing certificate will be used for this domain.
                  </span>
                  <span v-else>
                    A free Let's Encrypt certificate will be generated for this domain.
                  </span>
                </div>
              </v-alert>
            </v-col>

            <v-col cols="12">
              <v-switch
                v-model="form.ws_enabled"
                label="Enable WebSocket Support"
                color="primary"
                hide-details
              />
              <v-alert
                v-if="form.ws_enabled"
                type="info"
                variant="tonal"
                density="compact"
                class="mt-2"
              >
                <template v-slot:prepend>
                  <v-icon>mdi-information</v-icon>
                </template>
                <div class="text-caption">
                  WebSocket support will be added to the nginx configuration. This enables real-time communication for applications that require it.
                </div>
              </v-alert>
            </v-col>

            <v-col cols="12">
              <v-switch
                v-model="form.rate_limit_enabled"
                label="Enable Rate Limiting"
                color="primary"
                hide-details
                class="mb-2"
              />
              <v-text-field
                v-if="form.rate_limit_enabled"
                v-model.number="form.rate_limit_rps"
                label="Requests per second (per IP)"
                type="number"
                variant="outlined"
                density="compact"
                :rules="[v => (v > 0 && v <= 10000) || 'Must be between 1 and 10000']"
              />
              <v-alert
                v-if="form.rate_limit_enabled"
                type="info"
                variant="tonal"
                density="compact"
                class="mt-2"
              >
                <template v-slot:prepend>
                  <v-icon>mdi-information</v-icon>
                </template>
                <div class="text-caption">
                  Limits each IP address to this many requests per second (with some burst allowance) to protect against bots and scanners. Disable for proxies with legitimately high traffic.
                </div>
              </v-alert>
            </v-col>

            <v-col cols="12">
              <v-textarea
                v-model="form.allowed_ip_ranges"
                label="Allowed IP ranges"
                variant="outlined"
                density="compact"
                rows="2"
                auto-grow
                hint="Comma-separated IPs or CIDRs. Leave empty to keep the DNS record's allow list."
                persistent-hint
                :rules="[validateAllowedRanges]"
              />
            </v-col>

            <v-col cols="12">
              <v-text-field
                v-model.number="form.max_upload_mb"
                label="Max upload size (MB)"
                type="number"
                variant="outlined"
                density="compact"
                hint="Largest request body nginx will accept for this proxy"
                persistent-hint
                :rules="[v => (Number.isInteger(v) && v >= 1 && v <= 10240) || 'Must be a whole number of MB from 1 to 10240']"
              />
            </v-col>
          </v-row>
        </v-form>
      </v-card-text>

      <v-card-actions>
        <v-spacer></v-spacer>
        <v-btn
          color="grey"
          variant="text"
          @click="cancel"
          :disabled="saving"
        >
          Cancel
        </v-btn>
        <v-btn
          color="primary"
          @click="save"
          :loading="saving"
          :disabled="!formValid"
        >
          {{ editingProxy ? 'Update' : 'Create' }}
        </v-btn>
      </v-card-actions>
    </v-card>
  </v-dialog>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue';
import type { Certificate, Proxy, ProxyCreateRequest, ProxyUpdateRequest } from '../../types/api';

interface Props {
  show: boolean;
  editingProxy?: Proxy | null;
  initialData?: Partial<ProxyCreateRequest>;
  certificates?: Certificate[];
}

const props = defineProps<Props>();

const emit = defineEmits<{
  'update:show': [value: boolean];
  'save': [data: ProxyCreateRequest | ProxyUpdateRequest, isEdit: boolean];
  'cancel': [];
}>();

const formRef = ref();
const formValid = ref(false);
const saving = ref(false);

const form = ref<ProxyCreateRequest & { id?: number }>({
  name: '',
  domain: '',
  target_url: '',
  ssl_enabled: false,
  ws_enabled: false,
  rate_limit_enabled: true,
  rate_limit_rps: 15,
  max_upload_mb: 25,
  allowed_ip_ranges: '',
});

// Check if a certificate exists for the current domain
const existingCertificate = computed(() => {
  if (!form.value.domain || !props.certificates) {
    return null;
  }
  return props.certificates.find(cert => cert.domain === form.value.domain);
});

// Update SSL switch label based on whether cert exists
const sslSwitchLabel = computed(() => {
  if (existingCertificate.value) {
    return 'Enable SSL (use existing certificate)';
  }
  return 'Enable SSL (creates Let\'s Encrypt cert)';
});

// Watch for changes in props to update form
watch(() => props.show, (newValue) => {
  if (newValue) {
    resetForm();
    // If we have initial data and no editing proxy, populate the form
    if (props.initialData && !props.editingProxy) {
      populateFormFromInitialData();
    }
  }
});

watch(() => props.editingProxy, (newValue) => {
  if (newValue) {
    form.value = {
      id: newValue.id,
      name: newValue.name,
      domain: newValue.domain,
      target_url: newValue.target_url,
      ssl_enabled: newValue.ssl_enabled,
      ws_enabled: newValue.ws_enabled || false,
      rate_limit_enabled: newValue.rate_limit_enabled ?? true,
      rate_limit_rps: newValue.rate_limit_rps || 15,
      max_upload_mb: newValue.max_upload_mb ?? 25,
      allowed_ip_ranges: newValue.allowed_ip_ranges || '',
    };
  }
});

watch(() => props.initialData, (newValue) => {
  if (newValue && !props.editingProxy && props.show) {
    populateFormFromInitialData();
  }
});

const populateFormFromInitialData = () => {
  if (props.initialData) {
    form.value = {
      name: props.initialData.name || '',
      domain: props.initialData.domain || '',
      target_url: props.initialData.target_url || '',
      ssl_enabled: props.initialData.ssl_enabled || false,
      ws_enabled: props.initialData.ws_enabled || false,
      rate_limit_enabled: props.initialData.rate_limit_enabled ?? true,
      rate_limit_rps: props.initialData.rate_limit_rps || 15,
      max_upload_mb: props.initialData.max_upload_mb ?? 25,
      allowed_ip_ranges: props.initialData.allowed_ip_ranges || '',
    };
  }
};

const resetForm = () => {
  form.value = {
    name: '',
    domain: '',
    target_url: '',
    ssl_enabled: false,
    ws_enabled: false,
    rate_limit_enabled: true,
    rate_limit_rps: 15,
    max_upload_mb: 25,
    allowed_ip_ranges: '',
  };
  formValid.value = false;
  formRef.value?.reset();
};

const validateAllowedRanges = (value: string) => {
  if (!value || !value.trim()) return true;
  const octet = '(?:25[0-5]|2[0-4]\\d|1?\\d?\\d)';
  const ip = `${octet}\\.${octet}\\.${octet}\\.${octet}`;
  const pattern = new RegExp(`^${ip}(?:\\/(?:3[0-2]|[12]?\\d))?$`);
  const parts = value.split(/[,\n]/).map(part => part.trim()).filter(Boolean);
  return parts.every(part => pattern.test(part)) || 'Use IP addresses or CIDRs, separated by commas';
};

const cancel = () => {
  emit('cancel');
  emit('update:show', false);
};

const save = () => {
  if (!formValid.value) return;

  const isEdit = !!props.editingProxy;
  const data = isEdit
    ? { ...form.value } as ProxyUpdateRequest
    : { ...form.value } as ProxyCreateRequest;

  emit('save', data, isEdit);
  };
</script>
