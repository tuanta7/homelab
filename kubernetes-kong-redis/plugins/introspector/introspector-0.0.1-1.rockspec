package = "introspector"
version = "0.0.1-1"
source = {
   url = "git+https://github.com/tuanta7/homelab.git",
   tag = "0.0.1"
}
description = {
   summary = "",
   detailed = "",
   homepage = "https://github.com/tuanta7/homelab",
   license = "*** please specify a license ***"
}
dependencies = {
   "lua ~> 5.1"
   "lua-resty-http >= 1.10.0-1",
}
build = {
   type = "builtin",
   modules = {}
}
