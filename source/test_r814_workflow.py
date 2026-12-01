# coding: utf-8
import json, pathlib, tempfile, unittest
import test_existing_named_sizing_v103 as existing

class R814Workflow(unittest.TestCase):
    def scene(self,d):
        helper=existing.ExistingNamedSizingTests();m,f=helper.setup_scene()
        for n in m.NamedSelections.Children:n.Location.SelectionType=1
        return m,f,helper.inspect(f,d)
    def test_global_changes_only_element_size_and_never_generates(self):
        with tempfile.TemporaryDirectory() as d:
            m,f,s=self.scene(d); before=dict(vars(m.Mesh))
            r=f.run(d,'set_global_size',2,s,{'global_mm':9,'expected_global_size':'12mm'})
            self.assertEqual(r['status'],'ok',r.get('error'))
            self.assertEqual(m.Mesh.ElementSize,'9 [mm]')
            self.assertEqual(m.Mesh.count,0)
            for k,v in before.items():
                if k!='ElementSize':self.assertEqual(getattr(m.Mesh,k),v,k)
    def test_global_stale_value_is_rejected_before_write(self):
        with tempfile.TemporaryDirectory() as d:
            m,f,s=self.scene(d);m.Mesh.ElementSize='6mm'
            r=f.run(d,'set_global_size',2,s,{'global_mm':9,'expected_global_size':'12mm'})
            self.assertEqual(r['status'],'error');self.assertEqual(m.Mesh.ElementSize,'6mm')
    def test_explicit_send_only_does_not_create_or_retire_sizing(self):
        with tempfile.TemporaryDirectory() as d:
            m,f,s=self.scene(d)
            r=f.run(d,'publish_existing_sizing',2,s,{'existing_named_send':{'AM_Hole_01':True},'existing_named_scope_ids':{'AM_Hole_01':[31]},'existing_named_send_before':{'AM_Hole_01':False}})
            self.assertEqual(r['status'],'ok',r.get('error'))
            self.assertTrue(m.NamedSelections.Children[2].SendToSolver)
            self.assertEqual(m.Mesh.Children,[]);self.assertEqual(m.Mesh.count,0)
    def test_send_scope_mismatch_and_boundary_off_are_atomic(self):
        with tempfile.TemporaryDirectory() as d:
            m,f,s=self.scene(d)
            r=f.run(d,'publish_existing_sizing',2,s,{'existing_named_send':{'AM_Hole_01':True,'inlet':False},'existing_named_scope_ids':{'AM_Hole_01':[31],'inlet':[11]},'existing_named_send_before':{'AM_Hole_01':False,'inlet':True}})
            self.assertEqual(r['status'],'error');self.assertFalse(m.NamedSelections.Children[2].SendToSolver)
            r=f.run(d,'publish_existing_sizing',3,s,{'existing_named_send':{'AM_Hole_01':True},'existing_named_scope_ids':{'AM_Hole_01':[32]},'existing_named_send_before':{'AM_Hole_01':False}})
            self.assertEqual(r['status'],'error');self.assertFalse(m.NamedSelections.Children[2].SendToSolver)
    def test_new_sizing_uses_exact_named_label_and_tracks_owner(self):
        with tempfile.TemporaryDirectory() as d:
            m,f,s=self.scene(d)
            r=f.run(d,'publish_existing_sizing',2,s,{'existing_named_sizes':{'AM_Hole_01':1.8}})
            self.assertEqual(r['status'],'ok',r.get('error'))
            self.assertEqual(m.Mesh.Children[0].Name,'AM_Hole_01')
            again=f.run(d,'publish_existing_sizing',3,s,{'existing_named_sizes':{'AM_Hole_01':2.1}})
            self.assertEqual(again['status'],'ok',again.get('error'))
            self.assertEqual(len(m.Mesh.Children),1);self.assertEqual(m.Mesh.Children[0].ElementSize,'2.1 [mm]')
if __name__=='__main__':unittest.main()

class R814ShortNames(unittest.TestCase):
    def test_new_aux_names_are_short_and_repeat_is_idempotent(self):
        from test_editable_groups import EditableModel,Fixture,opt_in_reviewed_area_groups
        with tempfile.TemporaryDirectory() as d:
            m=EditableModel();f=Fixture(m)
            r=f.run(d,'inspect',101);s=json.loads((pathlib.Path(d)/'snapshot.json').read_text('utf8'))
            plan={'enabled_groups':opt_in_reviewed_area_groups(s)}
            r=f.run(d,'publish_names',102,s,plan)
            self.assertEqual(r['status'],'ok',r.get('error'))
            names=[n.Name for n in m.NamedSelections.Children if n.Name.startswith('AM_')]
            self.assertTrue(names);self.assertTrue(all(len(n)<20 and '_AP' not in n for n in names),names)
            f.run(d,'inspect',104)
            s=json.loads((pathlib.Path(d)/'snapshot.json').read_text('utf8'))
            r=f.run(d,'publish_names',103,s,plan)
            self.assertEqual(r['status'],'ok',r.get('error'))
            self.assertEqual([n.Name for n in m.NamedSelections.Children if n.Name.startswith('AM_')],names)

class R814TransferIsolation(unittest.TestCase):
    def test_element_marker_cannot_be_sent_even_when_ids_overlap_cad_faces(self):
        with tempfile.TemporaryDirectory() as d:
            h=existing.ExistingNamedSizingTests();m,f=h.setup_scene();ns=m.NamedSelections.Children[2]
            ns.Location.SelectionType=2
            s=h.inspect(f,d)
            r=f.run(d,'publish_existing_sizing',2,s,{'existing_named_send':{'AM_Hole_01':True},'existing_named_scope_ids':{'AM_Hole_01':[31]},'existing_named_send_before':{'AM_Hole_01':False}})
            self.assertEqual(r['status'],'error');self.assertFalse(ns.SendToSolver)

class R814LegacyLabelMigration(unittest.TestCase):
    def test_verified_old_managed_sizing_is_renamed_without_rebinding(self):
        import hashlib
        with tempfile.TemporaryDirectory() as d:
            h=existing.ExistingNamedSizingTests();m,f=h.setup_scene();s=h.inspect(f,d)
            ns=m.NamedSelections.Children[2];c=m.Mesh.AddSizing();c.NamedSelection=ns;c.ElementSize='2 [mm]'
            c.Name='AutoMesh_NS_AM_Hole_01_'+hashlib.sha1(b'AM_Hole_01').hexdigest()[:10]
            (pathlib.Path(d)/'editable_manifest.json').write_text(json.dumps({'status':'ready','project':s['project'],'fingerprint':s['fingerprint'],'prepared':[{'ns':ns.Name,'sizing':c.Name}]}),'utf8')
            r=f.run(d,'publish_existing_sizing',2,s,{'existing_named_sizes':{ns.Name:1.8}})
            self.assertEqual(r['status'],'ok',r.get('error'));self.assertEqual(c.Name,ns.Name)
            self.assertIs(c.NamedSelection,ns);self.assertEqual(len(m.Mesh.Children),1)

class R814Retirement(unittest.TestCase):
    def scene(self,d):
        h=existing.ExistingNamedSizingTests();m,f=h.setup_scene()
        for ns in m.NamedSelections.Children:ns.Location.SelectionType=1
        s=h.inspect(f,d)
        r=f.run(d,'publish_existing_sizing',2,s,{'existing_named_sizes':{'AM_Hole_01':1.8}})
        self.assertEqual(r['status'],'ok',r.get('error'))
        r=f.run(d,'publish_existing_sizing',3,s,{'existing_named_sizes':{}})
        self.assertEqual(r['status'],'ok',r.get('error'))
        return m,f,s
    def test_retired_identity_survives_repeat_and_reenable(self):
        with tempfile.TemporaryDirectory() as d:
            m,f,s=self.scene(d);c=m.Mesh.Children[0];self.assertTrue(c.Suppressed)
            r=f.run(d,'publish_existing_sizing',4,s,{'existing_named_sizes':{}})
            self.assertEqual(r['status'],'ok',r.get('error'))
            r=f.run(d,'publish_existing_sizing',5,s,{'existing_named_sizes':{'AM_Hole_01':2.2}})
            self.assertEqual(r['status'],'ok',r.get('error'));self.assertFalse(c.Suppressed);self.assertEqual(c.ElementSize,'2.2 [mm]')
    def test_send_only_preserves_retired_classification(self):
        with tempfile.TemporaryDirectory() as d:
            m,f,s=self.scene(d)
            r=f.run(d,'publish_existing_sizing',4,s,{'existing_named_send':{'AM_Hole_01':True},'existing_named_send_before':{'AM_Hole_01':False},'existing_named_scope_ids':{'AM_Hole_01':[31]}})
            self.assertEqual(r['status'],'ok',r.get('error'))
            manifest=json.loads((pathlib.Path(d)/'editable_manifest.json').read_text('utf8'))
            self.assertEqual(manifest['prepared'],[]);self.assertEqual(len(manifest['retired_managed']),1);self.assertTrue(m.Mesh.Children[0].Suppressed)
    def test_global_readback_failure_contains_known_before_and_after(self):
        with tempfile.TemporaryDirectory() as d:
            h=existing.ExistingNamedSizingTests();m,f=h.setup_scene();s=h.inspect(f,d)
            f.native_namespace={'Quantity':lambda text:'8 [mm]'}
            r=f.run(d,'set_global_size',2,s,{'global_mm':9,'expected_global_size':'12mm'})
            self.assertEqual(r['status'],'error');self.assertIn('before=12mm',r['error']);self.assertIn('after=8 [mm]',r['error'])

class R814ElementSizingIsolation(unittest.TestCase):
    def test_element_named_selection_cannot_be_bound_as_face_sizing(self):
        with tempfile.TemporaryDirectory() as d:
            h=existing.ExistingNamedSizingTests();m,f=h.setup_scene();m.NamedSelections.Children[2].Location.SelectionType=2
            s=h.inspect(f,d)
            r=f.run(d,'publish_existing_sizing',2,s,{'existing_named_sizes':{'AM_Hole_01':1.5}})
            self.assertEqual(r['status'],'error');self.assertEqual(m.Mesh.Children,[])

class R814RepeatNamingTransfer(unittest.TestCase):
    def test_repeat_naming_preserves_explicit_transfer_choice(self):
        from test_editable_groups import EditableModel,Fixture,opt_in_reviewed_area_groups
        with tempfile.TemporaryDirectory() as d:
            m=EditableModel();f=Fixture(m);f.run(d,'inspect',101)
            s=json.loads((pathlib.Path(d)/'snapshot.json').read_text('utf8'));plan={'enabled_groups':opt_in_reviewed_area_groups(s)}
            r=f.run(d,'publish_names',102,s,plan);self.assertEqual(r['status'],'ok',r.get('error'))
            target=next(n for n in m.NamedSelections.Children if n.Name.startswith('AM_'));target.SendToSolver=True
            f.run(d,'inspect',104);s=json.loads((pathlib.Path(d)/'snapshot.json').read_text('utf8'))
            r=f.run(d,'publish_names',105,s,plan);self.assertEqual(r['status'],'ok',r.get('error'));self.assertTrue(target.SendToSolver)
