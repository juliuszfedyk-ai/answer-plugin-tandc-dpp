// Plugin frontend entry point.
//
// Importing './gate' for its side effect mounts the global post-login agreement
// overlay as soon as the plugin bundle is loaded by Answer's plugin kit. The
// default export registers the admin management page as a `route`-type plugin.

import './gate';
import Component from './Component';
import info from './info.yaml';

export default {
  info: {
    slug_name: info.slug_name,
    type: info.type,
    route: info.route,
  },
  component: Component,
};
