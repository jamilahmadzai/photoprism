<template>
  <div class="p-tab p-tab-discover-memories">
    <div class="pa-2">
      <div class="text-center mb-6">
        <div class="text-h6">{{ $gettext(`On This Day`) }}</div>
        <div class="text-body-2 text-medium-emphasis mt-1">{{ dateLabel }}</div>
      </div>

      <div v-if="loading" class="py-8 text-center">
        <v-progress-circular color="primary" indeterminate />
      </div>

      <v-alert v-else-if="error" color="warning" variant="outlined" icon="mdi-alert-outline" class="mx-auto memories-alert">
        {{ $gettext(`Something went wrong, try again`) }}
      </v-alert>

      <v-alert v-else-if="memoryGroups.length === 0" color="surface-variant" variant="outlined" icon="mdi-image-off-outline" class="mx-auto memories-alert">
        {{ $gettext(`No pictures found`) }}
      </v-alert>

      <v-row v-else>
        <v-col v-for="group in memoryGroups" :key="group.year" cols="12" sm="6" lg="4">
          <v-card :to="{ name: 'browse', query: browseQuery(group.year) }" class="memory-card clickable">
            <v-img :src="group.cover.thumbnailUrl('tile_500')" aspect-ratio="1.5" cover />

            <v-card-text>
              <div class="d-flex align-center justify-space-between">
                <div class="text-h6">{{ group.year }}</div>
                <v-chip size="small" color="primary" variant="tonal">
                  {{ group.count }}
                </v-chip>
              </div>
            </v-card-text>
          </v-card>
        </v-col>
      </v-row>
    </div>
  </div>
</template>

<script>
import { DateTime } from "luxon";
import { Photo } from "model/photo";

export default {
  name: "PTabDiscoverMemories",
  data() {
    return {
      date: DateTime.local().startOf("day"),
      error: false,
      loading: true,
      memoryGroups: [],
    };
  },
  computed: {
    dateLabel() {
      return this.date.toLocaleString({ month: "long", day: "numeric" });
    },
  },
  created() {
    this.loadMemories();
  },
  methods: {
    browseQuery(year) {
      return {
        year,
        month: this.date.month,
        day: this.date.day,
        order: "oldest",
      };
    },
    groupMemories(photos) {
      const currentYear = this.date.year;
      const groups = new Map();

      photos.forEach((photo) => {
        const year = Number(photo?.Year);

        if (!Number.isInteger(year) || year <= 0 || year >= currentYear) {
          return;
        }

        if (!groups.has(year)) {
          groups.set(year, { year, count: 0, cover: photo });
        }

        groups.get(year).count += 1;
      });

      return Array.from(groups.values()).sort((a, b) => b.year - a.year);
    },
    async loadMemories() {
      const params = {
        count: 200,
        memories: "true",
        merged: true,
        offset: 0,
        order: "oldest",
      };

      if (this.$config.getSettings()?.features?.private) {
        params.public = "true";
      }

      try {
        const memories = [];

        for (let page = 0; page < 10; page++) {
          const response = await Photo.search(params);
          const models = Array.isArray(response.models) ? response.models : [];
          const total = Number(response.count);
          const limit = Number(response.limit);

          memories.push(...models);

          if (
            !models.length ||
            !Number.isFinite(limit) ||
            limit <= 0 ||
            (Number.isFinite(total) && memories.length >= total)
          ) {
            break;
          }

          params.offset += limit;
        }

        this.memoryGroups = this.groupMemories(memories);
      } catch {
        this.error = true;
      } finally {
        this.loading = false;
      }
    },
  },
};
</script>

<style scoped>
.memories-alert {
  max-width: 720px;
}

.memory-card {
  height: 100%;
}
</style>
