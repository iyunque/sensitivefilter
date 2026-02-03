import { createStore } from 'vuex'
import { authAPI } from '@/api'

export default createStore({
  state: {
    token: localStorage.getItem('token') || '',
    user: JSON.parse(localStorage.getItem('user') || 'null'),
    isAuthenticated: !!localStorage.getItem('token')
  },
  
  mutations: {
    SET_TOKEN(state, token) {
      state.token = token
      localStorage.setItem('token', token)
    },
    
    SET_USER(state, user) {
      state.user = user
      localStorage.setItem('user', JSON.stringify(user))
    },
    
    SET_AUTHENTICATED(state, isAuthenticated) {
      state.isAuthenticated = isAuthenticated
    },
    
    CLEAR_AUTH(state) {
      state.token = ''
      state.user = null
      state.isAuthenticated = false
      localStorage.removeItem('token')
      localStorage.removeItem('user')
    }
  },
  
  actions: {
    // 登录
    async login({ commit }, credentials) {
      try {
        const response = await authAPI.login(credentials)
        commit('SET_TOKEN', response.token)
        commit('SET_USER', response.user)
        commit('SET_AUTHENTICATED', true)
        return response
      } catch (error) {
        throw error
      }
    },
    
    // 注册
    async register({ commit }, userData) {
      try {
        const response = await authAPI.register(userData)
        return response
      } catch (error) {
        throw error
      }
    },
    
    // 获取用户信息
    async getProfile({ commit }) {
      try {
        const response = await authAPI.getProfile()
        commit('SET_USER', response.user)
        return response
      } catch (error) {
        throw error
      }
    },
    
    // 更新用户信息
    async updateProfile({ commit }, userData) {
      try {
        const response = await authAPI.updateProfile(userData)
        commit('SET_USER', response.user)
        return response
      } catch (error) {
        throw error
      }
    },
    
    // 修改密码
    async changePassword({ commit }, passwordData) {
      try {
        const response = await authAPI.changePassword(passwordData)
        return response
      } catch (error) {
        throw error
      }
    },
    
    // 登出
    async logout({ commit }) {
      try {
        await authAPI.logout()
      } catch (error) {
        // 即使API调用失败也清除本地状态
      } finally {
        commit('CLEAR_AUTH')
      }
    },
    
    // 检查认证状态
    checkAuth({ state, commit }) {
      if (state.token && state.user) {
        commit('SET_AUTHENTICATED', true)
        return true
      } else {
        commit('CLEAR_AUTH')
        return false
      }
    }
  },
  
  getters: {
    // 获取token
    token: state => state.token,
    
    // 获取当前用户
    user: state => state.user,
    
    // 获取用户ID
    userId: state => state.user?.id,
    
    // 获取用户名
    username: state => state.user?.username,
    
    // 获取用户角色
    userRole: state => state.user?.role,
    
    // 检查是否是管理员
    isAdmin: state => state.user?.role === 'admin',
    
    // 检查是否已认证
    isAuthenticated: state => state.isAuthenticated,
    
    // 获取用户完整信息
    userInfo: state => state.user
  }
})