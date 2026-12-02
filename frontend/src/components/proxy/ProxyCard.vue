<template>
  <v-card class="mb-2" variant="outlined">
    <v-card-title class="card-header">
      <div class="proxy-info">
        <v-icon :color="getStatusIconColor(proxy.status)" size="small">
          {{ getStatusIcon(proxy.status) }}
        </v-icon>
        <span class="responsive-title">{{ proxy.name }}</span>
        <v-chip :color="getStatusChipColor(proxy.status)" size="x-small">
          {{ proxy.status }}
        </v-chip>
        <v-chip
          v-if="hasMatchingCert"
          color="success"
          size="x-small"
        >
          <v-icon left size="x-small">mdi-lock</v-icon>
          SSL
        </v-chip>
        <v-chip
          v-if="proxy.ws_enabled"
          color="info"
          size="x-small"
        >
          <v-icon left size="x-small">mdi-web-sync</v-icon>
          WebSocket
        </v-chip>
      </div>
      <div class="card-actions">
        <v-btn
          :href="siteUrl"
          target="_blank"
          rel="noopener"
          size="small"
          variant="text"
          color="primary"
        >
          <v-icon>mdi-open-in-new</v-icon>
          <span class="d-none d-sm-inline">Open</span>
        </v-btn>
        <v-menu location="bottom end">
          <template #activator="{ props: menuProps }">
            <v-btn
              v-bind="menuProps"
              icon
              size="small"
              variant="text"
              aria-label="Proxy actions"
            >
              <v-icon>mdi-dots-vertical</v-icon>
            </v-btn>
          </template>
          <v-list density="compact" min-width="200">
            <v-list-item
              :prepend-icon="proxy.status === 'inactive' ? 'mdi-play' : 'mdi-pause'"
              :title="proxy.status === 'inactive' ? 'Enable' : 'Disable'"
              @click="emit('set-status', proxy, proxy.status === 'inactive' ? 'active' : 'inactive')"
            />
            <v-list-item
              prepend-icon="mdi-alert-circle-outline"
              title="Recent errors"
              @click="openErrors"
            />
            <v-list-item
              prepend-icon="mdi-pencil"
              title="Edit"
              @click="emit('edit', proxy)"
            />
            <v-list-item
              prepend-icon="mdi-cog-refresh"
              title="Regenerate config"
              :disabled="regenerating"
              @click="emit('regenerate', proxy)"
            />
            <v-list-item
              v-if="hasMatchingCert"
              prepend-icon="mdi-certificate"
              title="Certificate"
              @click="showCertificateInfo = true"
            />
            <v-list-item
              prepend-icon="mdi-delete"
              title="Delete"
              base-color="error"
              @click="emit('delete', proxy)"
            />
          </v-list>
        </v-menu>
      </div>
    </v-card-title>

    <v-card-text class="card-content">
      <div class="details-grid">
        <div class="detail-item">
          <div class="detail-label">Domain</div>
          <div class="detail-value">
            <a class="detail-link" :href="siteUrl" target="_blank" rel="noopener">{{ proxy.domain }}</a>
          </div>
        </div>

        <div class="detail-item">
          <div class="detail-label">Target URL</div>
          <div class="detail-value">{{ proxy.target_url }}</div>
        </div>

        <div class="detail-item">
          <div class="detail-label">Rate limit</div>
          <div class="detail-value">{{ proxy.rate_limit_enabled ? `${proxy.rate_limit_rps}/s` : 'Off' }}</div>
        </div>

        <div class="detail-item">
          <div class="detail-label">Updated</div>
          <div class="detail-value">{{ formatDate(proxy.updated_at) }}</div>
        </div>

        <div class="detail-item">
          <div class="detail-label">Max upload</div>
          <div class="detail-value">{{ proxy.max_upload_mb || 25 }} MB</div>
        </div>

        <div class="detail-item">
          <div class="detail-label">Access</div>
          <div class="detail-value">{{ proxy.allowed_ip_ranges || 'From DNS record' }}</div>
        </div>
      </div>

      <!-- Connected Containers -->
      <div v-if="
        proxy.connected_containers && proxy.connected_containers.length > 0
      " class="mt-2">
        <div class="text-caption text-grey-darken-2 mb-1">
          Connected Containers
        </div>
        <div class="d-flex flex-wrap gap-1">
          <v-chip v-for="container in proxy.connected_containers" :key="container.id" size="x-small" color="primary"
            variant="outlined">
            <v-icon left size="x-small">mdi-docker</v-icon>
            {{ container.name || 'Unnamed' }}
          </v-chip>
        </div>
      </div>
    </v-card-text>

    <v-dialog v-model="showErrors" max-width="720px">
      <v-card>
        <v-card-title>Recent errors for {{ proxy.domain }}</v-card-title>
        <v-card-text>
          <div v-if="loadingErrors" class="text-center py-4">
            <v-progress-circular indeterminate color="primary" />
          </div>
          <v-alert v-else-if="errorsMessage" type="warning" variant="tonal">
            {{ errorsMessage }}
          </v-alert>
          <v-list v-else-if="errorLines.length" density="compact">
            <v-list-item v-for="(line, index) in errorLines" :key="index">
              <v-list-item-title class="text-caption">{{ line.time }}</v-list-item-title>
              <v-list-item-subtitle style="white-space: normal;">{{ line.message }}</v-list-item-subtitle>
            </v-list-item>
          </v-list>
          <div v-else class="text-body-2">No recent 413 or upstream errors for this site.</div>
        </v-card-text>
        <v-card-actions>
          <v-spacer />
          <v-btn variant="text" @click="showErrors = false">Close</v-btn>
        </v-card-actions>
      </v-card>
    </v-dialog>

    <!-- Certificate Information Dialog -->
    <v-dialog v-model="showCertificateInfo" max-width="600px">
      <v-card>
        <v-card-title>
          <v-icon left>mdi-certificate</v-icon>
          SSL Certificate Information
        </v-card-title>

        <v-card-text>
          <div v-if="loadingCertificate" class="text-center py-4">
            <v-progress-circular indeterminate color="primary"></v-progress-circular>
            <div class="mt-2">Loading certificate information...</div>
          </div>

          <div v-else-if="certificateError" class="text-center py-4">
            <v-icon color="error" size="large">mdi-alert-circle</v-icon>
            <div class="mt-2 text-error">{{ certificateError }}</div>
          </div>

          <div v-else-if="certificate">
            <v-row>
              <v-col cols="12">
                <div class="text-caption text-grey-darken-2 mb-1">Domain</div>
                <div class="text-body-2 text-grey-darken-3 mb-3">
                  {{ certificate.domain }}
                </div>

                <div class="text-caption text-grey-darken-2 mb-1">Issuer</div>
                <div class="text-body-2 text-grey-darken-3 mb-3">
                  {{ certificate.issuer || 'Let\'s Encrypt' }}
                </div>

                <div class="text-caption text-grey-darken-2 mb-1">Expires</div>
                <div class="text-body-2 text-grey-darken-3 mb-3">
                  {{ formatDate(certificate.expires_at) }}
                  <v-chip :color="certificate.is_valid ? 'success' : 'error'" size="x-small" class="ml-2">
                    {{ certificate.is_valid ? 'Valid' : 'Expired' }}
                  </v-chip>
                </div>

                <div class="text-caption text-grey-darken-2 mb-1">Certificate Path</div>
                <div class="text-body-2 text-grey-darken-3 mb-3 font-mono text-caption">
                  {{ certificate.cert_path }}
                </div>

                <div class="text-caption text-grey-darken-2 mb-1">Private Key Path</div>
                <div class="text-body-2 text-grey-darken-3 mb-3 font-mono text-caption">
                  {{ certificate.key_path }}
                </div>

                <div class="text-caption text-grey-darken-2 mb-1">Created</div>
                <div class="text-body-2 text-grey-darken-3">
                  {{ formatDate(certificate.created_at) }}
                </div>
              </v-col>
            </v-row>
          </div>
        </v-card-text>

        <v-card-actions>
          <v-spacer></v-spacer>
          <v-btn color="grey" variant="text" @click="showCertificateInfo = false">
            Close
          </v-btn>
        </v-card-actions>
      </v-card>
    </v-dialog>
  </v-card>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue';
import { apiService } from '../../services/api';
import type { Certificate, Proxy, ProxyErrorLine } from '../../types/api';
import { publicProxyUrl } from '../../utils/proxy';

const props = defineProps<{
  proxy: Proxy;
  regenerating?: boolean;
}>();

const emit = defineEmits<{
  edit: [proxy: Proxy];
  delete: [proxy: Proxy];
  regenerate: [proxy: Proxy];
  'set-status': [proxy: Proxy, status: 'active' | 'inactive'];
}>();

const showErrors = ref(false);
const loadingErrors = ref(false);
const errorsMessage = ref<string | null>(null);
const errorLines = ref<ProxyErrorLine[]>([]);

const openErrors = async () => {
  showErrors.value = true;
  loadingErrors.value = true;
  errorsMessage.value = null;
  errorLines.value = [];
  try {
    const response = await apiService.getProxyErrors(props.proxy.id);
    errorLines.value = response.data || [];
    errorsMessage.value = response.error || null;
  } catch (err) {
    errorsMessage.value = err instanceof Error ? err.message : 'Failed to read nginx errors';
  } finally {
    loadingErrors.value = false;
  }
};

const siteUrl = computed(() => publicProxyUrl(props.proxy));

const showCertificateInfo = ref(false);
const loadingCertificate = ref(false);
const certificateError = ref<string | null>(null);
const certificate = ref<Certificate | null>(null);

const hasMatchingCert = computed(
  () => !!props.proxy.certificate && props.proxy.certificate.domain === props.proxy.domain
);

const loadCertificate = async (proxyId: number) => {
  try {
    loadingCertificate.value = true;
    certificateError.value = null;
    const response = await apiService.getProxyCertificate(proxyId);
    certificate.value = response.data;
  } catch (err) {
    certificateError.value = err instanceof Error ? err.message : 'Failed to load certificate information';
    certificate.value = null;
  } finally {
    loadingCertificate.value = false;
  }
};

// Watch for dialog opening to load certificate data
watch(showCertificateInfo, (newValue) => {
  if (newValue && hasMatchingCert.value) {
    loadCertificate(props.proxy.id);
  }
});


const getStatusIconColor = (status: string): string => {
  switch (status) {
    case 'active':
      return 'green';
    case 'inactive':
      return 'orange';
    case 'error':
      return 'red';
    default:
      return 'grey';
  }
};

const getStatusIcon = (status: string): string => {
  switch (status) {
    case 'active':
      return 'mdi-check-circle';
    case 'inactive':
      return 'mdi-pause-circle';
    case 'error':
      return 'mdi-alert-circle';
    default:
      return 'mdi-help-circle';
  }
};

const getStatusChipColor = (status: string): string => {
  switch (status) {
    case 'active':
      return 'green';
    case 'inactive':
      return 'orange';
    case 'error':
      return 'red';
    default:
      return 'grey';
  }
};

const formatDate = (dateString: string) => {
  return new Date(dateString).toLocaleString();
};
</script>

<style scoped>
.proxy-info {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: var(--space-1);
  min-width: 0;
  flex: 1;
}

/* Keep the title and actions on one row, including on a phone. */
@media (max-width: 600px) {
  .proxy-info {
    justify-content: flex-start;
  }
}

/* Very small screens */
@media (max-width: 400px) {
  .card-actions .v-btn span {
    display: none;
  }

  .card-actions .v-btn {
    min-width: 40px;
    width: auto;
  }
}

/* Touch optimization */
@media (max-width: 768px) {
  .card-actions .v-btn {
    min-height: 36px;
    touch-action: manipulation;
  }
}
</style>
