// Copyright 2019 Yunion
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package component

import (
	"testing"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	corelisters "k8s.io/client-go/listers/core/v1"
	"k8s.io/client-go/tools/cache"

	"yunion.io/x/onecloud-operator/pkg/apis/onecloud/v1alpha1"
)

type fakePVCFactory struct {
	cloudComponentFactory
	disabled bool
}

func (f *fakePVCFactory) getProductVersions() []v1alpha1.ProductVersion {
	return []v1alpha1.ProductVersion{v1alpha1.ProductVersionCMP}
}

func (f *fakePVCFactory) IsDisabled(oc *v1alpha1.OnecloudCluster) bool {
	return f.disabled
}

func (f *fakePVCFactory) getPVC(oc *v1alpha1.OnecloudCluster, zone string) (*corev1.PersistentVolumeClaim, error) {
	return &corev1.PersistentVolumeClaim{
		ObjectMeta: metav1.ObjectMeta{Name: "default-glance", Namespace: oc.GetNamespace()},
	}, nil
}

type fakePVCControl struct {
	created []string
}

func (c *fakePVCControl) CreatePVC(oc *v1alpha1.OnecloudCluster, pvc *corev1.PersistentVolumeClaim) error {
	c.created = append(c.created, pvc.GetName())
	return nil
}

func (c *fakePVCControl) UpdatePVC(oc *v1alpha1.OnecloudCluster, pvc *corev1.PersistentVolumeClaim) (*corev1.PersistentVolumeClaim, error) {
	return pvc, nil
}

func (c *fakePVCControl) DeletePVC(oc *v1alpha1.OnecloudCluster, pvc *corev1.PersistentVolumeClaim) error {
	return nil
}

func TestSyncPVC(t *testing.T) {
	for _, tt := range []struct {
		name     string
		disabled bool
		want     int
	}{
		{name: "enabled component gets its claim", disabled: false, want: 1},
		{name: "disabled component gets no claim", disabled: true, want: 0},
	} {
		t.Run(tt.name, func(t *testing.T) {
			oc := &v1alpha1.OnecloudCluster{
				ObjectMeta: metav1.ObjectMeta{Name: "default", Namespace: "onecloud"},
				Spec:       v1alpha1.OnecloudClusterSpec{ProductVersion: v1alpha1.ProductVersionCMP},
			}
			ctl := &fakePVCControl{}
			indexer := cache.NewIndexer(cache.MetaNamespaceKeyFunc, cache.Indexers{cache.NamespaceIndex: cache.MetaNamespaceIndexFunc})
			m := &ComponentManager{pvcControl: ctl, pvcLister: corelisters.NewPersistentVolumeClaimLister(indexer)}
			if err := m.syncPVC(oc, &fakePVCFactory{disabled: tt.disabled}, ""); err != nil {
				t.Fatalf("syncPVC: %v", err)
			}
			if len(ctl.created) != tt.want {
				t.Errorf("created claims %v, want %d", ctl.created, tt.want)
			}
		})
	}
}
