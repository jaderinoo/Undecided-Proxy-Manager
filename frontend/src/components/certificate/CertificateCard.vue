<template>
  <v-card class="mb-2" :color="getStatusColor()" variant="outlined">
    <v-card-title class="d-flex align-center py-2">
      <v-icon :color="getStatusIconColor()" class="mr-2" size="small">
        {{ getStatusIcon() }}
      </v-icon>
      <span class="text-subtitle-1 font-weight-medium text-grey-darken-3">{{
        certificate.domain
      }}</span>
      <v-spacer></v-spacer>
      <v-chip :color="getValidityChipColor()" size="x-small" class="mr-2">
        {{ daysUntilExpiry() > 0 && certificate.is_valid ? 'Valid' : 'Invalid' }}
      </v-chip>
      <v-chip :color="getExpiryChipColor()" size="x-small" class="mr-2">
        {{ getExpiryText() }}
      </v-chip>
      <v-menu location="bottom end">
        <template #activator="{ props: menuProps }">
          <v-btn
            v-bind="menuProps"
            icon
            size="small"
            variant="text"
            aria-label="Certificate actions"
          >
            <v-icon>mdi-dots-vertical</v-icon>
          </v-btn>
        </template>
        <v-list density="compact" min-width="200">
          <v-list-item
            prepend-icon="mdi-refresh"
            title="Renew"
            :disabled="isRenewing"
            @click="renewCertificate"
          />
          <v-list-item
            prepend-icon="mdi-server-network"
            title="Show proxies"
            @click="viewProxies"
          />
          <v-list-item
            prepend-icon="mdi-file-document-outline"
            :title="showPaths ? 'Hide paths' : 'Show paths'"
            @click="showPaths = !showPaths"
          />
          <v-list-item
            prepend-icon="mdi-delete"
            title="Delete"
            base-color="error"
            :disabled="isDeleting"
            @click="deleteCertificate"
          />
        </v-list>
      </v-menu>
    </v-card-title>

    <v-card-text class="py-2">
      <v-row>
        <v-col cols="12" md="6">
          <div class="text-caption text-grey-darken-2 mb-1">Expires</div>
          <div class="text-body-2 text-grey-darken-3 mb-1">
            {{ formatDate(certificate.expires_at) }}
          </div>
        </v-col>

        <v-col cols="12" md="6">
          <div class="text-caption text-grey-darken-2 mb-1">Created</div>
          <div class="text-body-2 text-grey-darken-3 mb-1">
            {{ formatDate(certificate.created_at) }}
          </div>
        </v-col>
      </v-row>

      <v-row v-if="showPaths">
        <v-col cols="12">
          <div class="text-caption text-grey-darken-2 mb-1">Certificate path</div>
          <div class="text-body-2 text-grey-darken-3 mb-1 font-mono">
            {{ certificate.cert_path }}
          </div>
          <div class="text-caption text-grey-darken-2 mb-1">Key path</div>
          <div class="text-body-2 text-grey-darken-3 mb-1 font-mono">
            {{ certificate.key_path }}
          </div>
        </v-col>
      </v-row>

      <div v-if="showProxies && proxies.length > 0" class="mt-2">
            <div class="text-caption text-grey-darken-2 mb-1">
              Proxy Details
            </div>
            <v-list density="compact">
              <v-list-item
                v-for="proxy in proxies"
                :key="proxy.id"
                class="px-0 py-1"
              >
                <template v-slot:prepend>
                  <v-icon size="x-small" color="grey-darken-2"
                    >mdi-server-network</v-icon
                  >
                </template>
                <v-list-item-title class="text-body-2 text-grey-darken-3">
                  {{ proxy.name }}
                </v-list-item-title>
                <v-list-item-subtitle class="text-caption text-grey-darken-2">
                  {{ proxy.domain }} → {{ proxy.target_url }}
                </v-list-item-subtitle>
                <template v-slot:append>
                  <v-chip
                    :color="getProxyStatusColor(proxy.status)"
                    size="x-small"
                    variant="outlined"
                  >
                    {{ proxy.status }}
                  </v-chip>
                </template>
              </v-list-item>
            </v-list>
      </div>
    </v-card-text>

    <ConfirmationDialog
      v-model:show="showDeleteDialog"
      title="Delete certificate"
      :message="`Delete the certificate for ${certificate.domain}?`"
      icon="mdi-delete-alert"
      icon-color="error"
      confirm-text="Delete"
      confirm-color="error"
      :loading="isDeleting"
      @confirm="confirmDelete"
    />
  </v-card>
</template>

<script setup lang="ts">
import { ref } from 'vue';
import apiService from '../../services/api';
import type { Certificate, Proxy } from '../../types/api';
import { getDaysUntilExpiry } from '../../utils/certificate';
import ConfirmationDialog from '../ui/ConfirmationDialog.vue';

interface Props {
  certificate: Certificate;
}

const props = defineProps<Props>();

const emit = defineEmits<{
  deleted: [id: number];
  renewed: [certificate: Certificate];
}>();

const showProxies = ref(false);
const showPaths = ref(false);
const showDeleteDialog = ref(false);
const proxies = ref<Proxy[]>([]);
const isRenewing = ref(false);
const isDeleting = ref(false);

const viewProxies = async () => {
  if (showProxies.value) {
    showProxies.value = false;
    return;
  }

  try {
    const response = await apiService.getCertificateProxies(
      props.certificate.id
    );
    proxies.value = response.data;
    showProxies.value = true;
  } catch (error) {
    console.error('Failed to fetch certificate proxies:', error);
  }
};

const renewCertificate = async () => {
  if (isRenewing.value) return;

  isRenewing.value = true;
  try {
    const response = await apiService.renewCertificate(props.certificate.id);
    emit('renewed', response.data);
  } catch (error) {
    console.error('Failed to renew certificate:', error);
  } finally {
    isRenewing.value = false;
  }
};

const deleteCertificate = () => {
  if (isDeleting.value) return;
  showDeleteDialog.value = true;
};

const confirmDelete = async () => {
  if (isDeleting.value) return;

  isDeleting.value = true;
  try {
    await apiService.deleteCertificate(props.certificate.id);
    emit('deleted', props.certificate.id);
  } catch (error) {
    console.error('Failed to delete certificate:', error);
  } finally {
    isDeleting.value = false;
    showDeleteDialog.value = false;
  }
};

const daysUntilExpiry = () =>
  getDaysUntilExpiry(props.certificate.expires_at);

const getStatusColor = () => {
  const days = daysUntilExpiry();

  if (days <= 0) return 'red-lighten-5';
  if (days < 7) return 'orange-lighten-5';
  if (days <= 30) return 'yellow-lighten-5';
  if (!props.certificate.is_valid) return 'red-lighten-5';
  return 'green-lighten-5';
};

const getStatusIconColor = () => {
  const days = daysUntilExpiry();

  if (days <= 0) return 'red';
  if (days < 7) return 'orange';
  if (days <= 30) return 'yellow';
  if (!props.certificate.is_valid) return 'red';
  return 'green';
};

const getStatusIcon = () => {
  const days = daysUntilExpiry();

  if (days <= 0) return 'mdi-certificate-remove';
  if (days < 7) return 'mdi-certificate-alert';
  if (days <= 30) return 'mdi-certificate-clock';
  if (!props.certificate.is_valid) return 'mdi-certificate-remove';
  return 'mdi-certificate';
};

const getValidityChipColor = () => {
  return daysUntilExpiry() > 0 && props.certificate.is_valid ? 'green' : 'red';
};

const getExpiryChipColor = () => {
  const days = daysUntilExpiry();

  if (days <= 0) return 'red';
  if (days < 7) return 'orange';
  if (days <= 30) return 'yellow';
  return 'green';
};

const getExpiryText = () => {
  const days = daysUntilExpiry();

  if (days < 0) return 'Expired';
  if (days === 0) return 'Today';
  if (days === 1) return 'Tomorrow';
  return `${days}d`;
};

const getProxyStatusColor = (status: string): string => {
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
.font-mono {
  font-family: 'Courier New', monospace;
}

.action-btn {
  min-width: auto;
  padding: 4px 8px;
  font-size: 0.75rem;
  text-transform: none;
  letter-spacing: normal;
}

/* On mobile, make buttons more touchable */
@media (max-width: 768px) {
  .action-btn {
    min-height: 36px;
    touch-action: manipulation;
    padding: 8px 12px;
  }
}
</style>
