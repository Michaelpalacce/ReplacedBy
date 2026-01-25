<template>
  <div class="carousel-container" @mouseenter="pauseCarousel" @mouseleave="resumeCarousel">
    <div class="carousel-track" :style="{ transform: `translateX(${position}px)` }">
      <div v-for="(post, index) in doubledPosts" class="carousel-item">
        <div class="p-4 bg-ctp-surface1 rounded-lg shadow-xl h-full flex flex-col justify-between">
          <div class="text-center mb-2">
            <p v-if="post.name" class="text-ctp-lavender font-bold text-lg mb-1">{{ post.name }}</p>
            <div class="flex flex-wrap justify-center gap-x-2 text-sm text-ctp-sapphire">
              <span v-if="post.sectorName" class="font-medium">{{ post.sectorName }}</span>
              <span v-if="post.jobTitle" class="font-medium">{{ post.jobTitle }}</span>
            </div>
            <p v-if="post.countryName" class="text-ctp-mauve text-xs mt-1">
              {{ post.countryName }}
            </p>
          </div>
          <p class="text-ctp-text text-center text-base flex-grow flex items-center justify-center">
            "{{ truncatedMessage(post.message) }}"
          </p>
        </div>
      </div>
    </div>
  </div>
</template>

<script lang="ts">
import { defineComponent } from 'vue'
import api from '../app/main/communicator'
import { type PostPayload as Post } from '../app/main/communicator'

export default defineComponent({
  name: 'CarouselComponent',
  data() {
    return {
      posts: [] as Post[],
      position: 70,
      animationFrameId: 0,
      currentPage: 1,
      limit: 100,
      total: 0,
      isPaused: false,
      isLoading: false,
    }
  },
  computed: {
    doubledPosts(): Post[] {
      return [...this.posts, ...this.posts]
    },
    truncatedMessage() {
      return (message: string) => {
        const maxLength = 100
        if (message.length > maxLength) {
          return message.substring(0, maxLength) + '...'
        }
        return message
      }
    },
  },
  async mounted() {
    await this.fetchPosts()
    this.startCarousel()
  },
  beforeUnmount() {
    cancelAnimationFrame(this.animationFrameId)
  },
  methods: {
    async fetchPosts() {
      if (this.isLoading) return
      this.isLoading = true
      try {
        const response = await api.getApprovedPosts(this.currentPage, this.limit)
        if (response && response.data && Array.isArray(response.data.posts)) {
          this.posts = [...this.posts, ...response.data.posts]
          this.total = response.data.total
          this.currentPage++
        } else {
          console.error('Invalid response structure:', response)
        }
      } catch (error) {
        console.error('Failed to fetch posts:', error)
      } finally {
        this.isLoading = false
      }
    },
    startCarousel() {
      if (this.isPaused) return

      const scroll = async () => {
        this.position -= 2 // Adjust speed as needed

        const track = this.$el.querySelector('.carousel-track')
        if (track) {
          const trackWidth = track.scrollWidth
          if (this.position <= -trackWidth / 2) {
            this.position = 0
            if (this.posts.length < this.total) {
              await this.fetchPosts()
            } else if (this.total > 0) {
              // All posts have been fetched, reset to loop from start
              this.currentPage = 1
              this.posts = []
              await this.fetchPosts()
            }
          }
        }

        this.animationFrameId = requestAnimationFrame(scroll)
      }
      scroll()
    },
    pauseCarousel() {
      this.isPaused = true
      cancelAnimationFrame(this.animationFrameId)
    },
    resumeCarousel() {
      this.isPaused = false
      this.startCarousel()
    },
  },
})
</script>

<style scoped>
.carousel-container {
  width: 100%;
  overflow: hidden;
  position: relative;
  padding: 2rem 0;
  -webkit-mask-image: linear-gradient(to right, transparent, black 20%, black 80%, transparent);
  mask-image: linear-gradient(to right, transparent, black 20%, black 80%, transparent);
}

.carousel-track {
  display: flex;
  gap: 2rem;
  align-items: stretch;
}

.carousel-item {
  flex-shrink: 0;
  width: 300px;
  height: auto;
}

.carousel-item > div {
  min-height: 200px;
}
</style>
