<template>
  <AppLayout @refresh="load">
    <v-container>
      <v-row class="mb-4">
        <v-col cols="12" sm="4">
          <QuickStatCard
            :value="proxies.length"
            label="Proxies"
            icon="mdi-server-network"
            color="primary"
            icon-color="primary"
          />
        </v-col>
        <v-col cols="12" sm="4">
          <QuickStatCard
            :value="downProxies.length"
            label="Down"
            icon="mdi-alert-circle"
            color="error"
            icon-color="error"
          />
        </v-col>
        <v-col cols="12" sm="4">
          <QuickStatCard
            :value="expiringCertificates.length"
            label="Certs expiring"
            icon="mdi-certificate"
            color="warning"
            icon-color="warning"
          />
        </v-col>
      </v-row>

      <v-row>
        <v-col cols="12" md="6">
          <v-card>
            <v-card-title class="d-flex align-center">
              Sites down
              <v-spacer />
              <v-btn variant="text" size="small" to="/proxies">All proxies</v-btn>
            </v-card-title>
            <v-card-text>
              <v-alert v-if="error" type="error" variant="tonal" class="mb-3">{{ error }}</v-alert>
              <div v-if="loading" class="text-center py-4">
                <v-progress-circular indeterminate color="primary" />
              </div>
              <v-list v-else-if="downProxies.length" density="compact">
                <v-list-item
                  v-for="proxy in downProxies"
                  :key="proxy.id"
                  :href="siteUrl(proxy)"
                  target="_blank"
                >
                  <v-list-item-title>{{ proxy.domain }}</v-list-item-title>
                  <v-list-item-subtitle>{{ proxy.target_url }}</v-list-item-subtitle>
                </v-list-item>
              </v-list>
              <div v-else class="text-body-2">Every enabled site answered.</div>
            </v-card-text>
          </v-card>
        </v-col>

        <v-col cols="12" md="6">
          <v-card>
            <v-card-title class="d-flex align-center">
              Certificates expiring soon
              <v-spacer />
              <v-btn variant="text" size="small" to="/certificates">All certificates</v-btn>
            </v-card-title>
            <v-card-text>
              <v-list v-if="expiringCertificates.length" density="compact">
                <v-list-item v-for="cert in expiringCertificates" :key="cert.id">
                  <v-list-item-title>{{ cert.domain }}</v-list-item-title>
                  <v-list-item-subtitle>{{ expiryText(cert.expires_at) }}</v-list-item-subtitle>
                </v-list-item>
              </v-list>
              <div v-else class="text-body-2">No certificates expire in the next 30 days.</div>
            </v-card-text>
          </v-card>
        </v-col>
      </v-row>
    </v-container>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue';
import AppLayout from '../components/layout/AppLayout.vue';
import QuickStatCard from '../components/ui/QuickStatCard.vue';
import { apiService } from '../services/api';
import type { Certificate, Proxy } from '../types/api';
import { getDaysUntilExpiry, isExpiringSoon } from '../utils/certificate';
import { publicProxyUrl } from '../utils/proxy';

const proxies = ref<Proxy[]>([]);
const certificates = ref<Certificate[]>([]);
const loading = ref(true);
const error = ref<string | null>(null);

const downProxies = computed(() => proxies.value.filter(proxy => proxy.status === 'error'));

const expiringCertificates = computed(() =>
  certificates.value
    .filter(cert => isExpiringSoon(cert.expires_at))
    .sort((a, b) => getDaysUntilExpiry(a.expires_at) - getDaysUntilExpiry(b.expires_at))
);

const siteUrl = (proxy: Proxy) => publicProxyUrl(proxy);

const expiryText = (expiresAt: string) => {
  const days = getDaysUntilExpiry(expiresAt);
  if (days <= 0) return 'Expired';
  if (days === 1) return 'Expires tomorrow';
  return `Expires in ${days} days`;
};

const refreshProxyStatus = async () => {
  try {
    const response = await apiService.checkProxies();
    const byId = new Map((response.data || []).map(item => [item.id, item.status]));
    proxies.value.forEach(proxy => {
      const status = byId.get(proxy.id);
      if (status) proxy.status = status;
    });
  } catch {
    // Keep the stored status when the probe cannot run.
  }
};

const load = async () => {
  try {
    loading.value = true;
    error.value = null;
    const [proxyResponse, certificateResponse] = await Promise.all([
      apiService.getProxies(),
      apiService.getCertificates(),
    ]);
    proxies.value = proxyResponse.data || [];
    certificates.value = certificateResponse.data || [];
    loading.value = false;
    await refreshProxyStatus();
  } catch (err) {
    error.value = err instanceof Error ? err.message : 'Failed to load dashboard';
    proxies.value = [];
    certificates.value = [];
    loading.value = false;
  }
};

onMounted(load);
</script>
